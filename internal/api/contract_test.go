package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/release"
	"github.com/haspadar/matilda-geo/internal/sample"
)

// The contract uses explicit operation paths and local component references.
type contractRef struct {
	Ref string `yaml:"$ref"`
}

type contractResponse struct {
	Headers map[string]contractRef
	Ref     string `yaml:"$ref"`
	Content map[string]struct{ Schema contractRef }
}

type contractOperation struct {
	Parameters []contractRef
	Responses  map[string]contractResponse
	Servers    []any
	Security   *[]map[string][]string
}

type pageBounds struct{ Minimum, Maximum, Default int }

type contract struct {
	OpenAPI    string
	Security   []map[string][]string
	Servers    []any
	Paths      map[string]map[string]contractOperation
	Components struct {
		Responses  map[string]contractResponse
		Parameters map[string]struct {
			Name, In string
			Required bool
			Schema   pageBounds
		}
		SecuritySchemes map[string]struct{ Type, Scheme string } `yaml:"securitySchemes"`
	}
	compiler *jsonschema.Compiler
}

const contractURI = "https://example.invalid/openapi"

func loadContract(t *testing.T) *contract {
	t.Helper()
	data, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc contract
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.1.") || len(doc.Paths) == 0 || len(doc.Servers) != 0 {
		t.Fatal("expected an OpenAPI 3.1 document with explicit full paths")
	}
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	doc.compiler = jsonschema.NewCompiler()
	doc.compiler.UseLoader(jsonschema.SchemeURLLoader{})
	doc.compiler.AssertFormat()
	if err := doc.compiler.AddResource(contractURI, raw); err != nil {
		t.Fatal(err)
	}
	return &doc
}

func TestOpenAPIRoutes(t *testing.T) {
	doc := loadContract(t)
	scheme := doc.Components.SecuritySchemes["bearer"]
	if scheme.Type != "http" || scheme.Scheme != "bearer" || len(doc.Security) != 1 || doc.Security[0]["bearer"] == nil {
		t.Fatal("all operations must require HTTP bearer authentication")
	}
	registered := routes()
	if len(doc.Paths) != len(registered) {
		t.Fatalf("got %d documented paths for %d GET routes", len(doc.Paths), len(registered))
	}
	for _, route := range registered {
		if !strings.HasPrefix(route.path, "/v1/") {
			t.Fatalf("unversioned or unsupported route: %s", route.path)
		}
		methods := doc.Paths[route.path]
		op, ok := methods[strings.ToLower(route.method)]
		if !ok || len(methods) != 1 || len(op.Servers) != 0 || op.Security != nil || route.method != http.MethodGet {
			t.Fatalf("route mismatch: %s %s", route.method, route.path)
		}
		if op.Responses["200"].Headers["Catalogue-Attribution"].Ref != "#/components/headers/CatalogueAttribution" {
			t.Fatalf("%s: missing attribution header contract", route.path)
		}
		checkContractParameters(t, doc, op, route)
		delete(doc.Paths, route.path)
	}
}

func checkContractParameters(t *testing.T, doc *contract, op contractOperation, route endpoint) {
	t.Helper()
	want := append([]string{"lang", "version"}, route.fields...)
	if strings.Contains(route.path, "{id}") {
		want = append(want, "id")
	}
	var got []string
	for _, ref := range op.Parameters {
		param := doc.Components.Parameters[strings.TrimPrefix(ref.Ref, "#/components/parameters/")]
		if (param.Name == "id" && param.In != "path") || (param.Name != "id" && param.In != "query") {
			t.Fatalf("%s: misplaced parameter %s", route.path, ref.Ref)
		}
		required := param.Name == "id"
		if param.Required != required {
			t.Fatalf("%s: expected required=%t for %s", route.path, required, param.Name)
		}
		if param.Name == "limit" && param.Schema != (pageBounds{Minimum: 1, Maximum: 100, Default: 20}) {
			t.Fatalf("%s: unexpected limit bounds or default: %+v", route.path, param.Schema)
		}
		got = append(got, param.Name)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("%s: got parameters %v, want %v", route.path, got, want)
	}
}

type contractCase struct {
	path, query string
	status      int
}

func TestOpenAPIResponses(t *testing.T) {
	doc := loadContract(t)
	data, err := sample.Germany()
	if err != nil {
		t.Fatal(err)
	}
	token := strings.Repeat("x", 32)
	for _, tc := range []contractCase{
		{"/v1/countries", "", 200},
		{"/v1/locations/{id}", "?lang=ru", 200},
		{"/v1/locations", "?limit=1", 200},
		{"/v1/locations", "?q=zzzz", 200},
		{"/v1/locations", "?date=2026-01-01", 400},
		{"/v1/countries", "", 401},
		{"/v1/locations/{id}", "", 404},
		{"/v1/countries", "", 405},
		{"/v1/countries", "?version=old", 410},
		{"/v1/countries", "", 503},
	} {
		t.Run(fmt.Sprintf("%s/%d", strings.TrimPrefix(tc.path, "/"), tc.status), func(t *testing.T) {
			w := contractRead(t, tc, data, token)
			body := doc.validate(t, tc, w)
			if tc.status != 200 && body["status"] != float64(tc.status) {
				t.Fatalf("problem status mismatch: %v", body)
			}
		})
	}
}

type failedRead struct{ err error }

func (f failedRead) Browse(catalogue.Filter) (catalogue.Page, error) {
	return catalogue.Page{}, f.err
}

func contractRead(t *testing.T, tc contractCase, data Reader, token string) *httptest.ResponseRecorder {
	t.Helper()
	id := "p003"
	switch tc.status {
	case 404:
		id = "unknown"
	case 503:
		data = failedRead{fmt.Errorf("private failure")}
	}
	h, err := New(data, token)
	if err != nil {
		t.Fatal(err)
	}
	target := strings.Replace(tc.path, "{id}", id, 1) + tc.query
	method := http.MethodGet
	if tc.status == 405 {
		method = http.MethodPost
	}
	req := httptest.NewRequest(method, target, nil)
	if tc.status != 401 {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func (doc *contract) validate(t *testing.T, tc contractCase, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if w.Code != tc.status {
		t.Fatalf("got %d, want %d", w.Code, tc.status)
	}
	response := doc.Paths[tc.path]["get"].Responses[strconv.Itoa(w.Code)]
	if tc.status == 405 {
		// A rejected method is not itself an OpenAPI operation.
		response = doc.Components.Responses["Error405"]
	}
	if response.Ref != "" {
		response = doc.Components.Responses[strings.TrimPrefix(response.Ref, "#/components/responses/")]
	}
	media := w.Header().Get("Content-Type")
	ref := response.Content[media].Schema.Ref
	if !strings.HasPrefix(ref, "#/components/schemas/") {
		t.Fatalf("no response schema for %d %s", w.Code, media)
	}
	schema, err := doc.compiler.Compile(contractURI + ref)
	if err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(value); err != nil {
		t.Fatal(err)
	}
	return value
}

const storedCredits = "Register (2026) & contributors"

func attributedManifest(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../release/testdata/first.json")
	if err != nil {
		t.Fatal(err)
	}
	var input map[string]any
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatal(err)
	}
	input["Attribution"] = storedCredits
	data, err = json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "attributed.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStoredReleaseContract(t *testing.T) {
	dir := t.TempDir()
	version, err := release.Publish(dir, attributedManifest(t))
	if err != nil {
		t.Fatal(err)
	}
	if err = release.Activate(dir, version); err != nil {
		t.Fatal(err)
	}
	data, err := release.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.Repeat("x", 32)
	h, err := NewLive(func() *catalogue.Catalogue { return data }, token)
	if err != nil {
		t.Fatal(err)
	}
	doc := loadContract(t)
	type routeCase struct{ route, id, query string }
	for _, tc := range []routeCase{
		{"/v1/countries", "", ""},
		{"/v1/locations/{id}", "s", ""},
		{"/v1/locations", "", "&q=south"},
	} {
		target := strings.Replace(tc.route, "{id}", tc.id, 1) + "?version=" + version + tc.query
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		doc.checkStoredResponse(t, tc.route, version, w)
	}
}

func (doc *contract) checkStoredResponse(t *testing.T, path, version string, w *httptest.ResponseRecorder) {
	t.Helper()
	body := doc.validate(t, contractCase{path: path, status: 200}, w)
	if w.Header().Get("Catalogue-Attribution") != storedCredits {
		t.Fatalf("%s: unexpected headers %v", path, w.Header())
	}
	if body["version"] != version {
		t.Fatalf("%s returned stale metadata: %v", path, body)
	}
	if items, ok := body["items"].([]any); ok && len(items) != 1 {
		t.Fatalf("%s: %v", path, items)
	}
}

func TestCurrentLocationContract(t *testing.T) {
	data, err := catalogue.NewLocations("current", "2026-01-01", "Source", []catalogue.Location{
		{ID: "de", Name: "Germany", ISO: "DE", Type: "country", ISO3: "DEU", Flag: "🇩🇪", Currency: "EUR", PhoneCode: "49", Capital: "Berlin"},
		{ID: "csc-state-1", Name: "Bavaria", Type: "state", ParentID: "de", CountryID: "de"},
		{ID: "csc-1", Name: "Munich", Native: "München", Aliases: []string{"Muenchen"}, Type: "city", TypeLocal: "Stadt",
			CountryID: "de", StateID: "csc-state-1", ParentID: "csc-state-1", Translations: map[string]string{"de": "München"},
			Latitude: new(48.14), Longitude: new(11.57), WikidataID: "Q1726", Timezone: "Europe/Berlin",
			Population: new(1500000), PopulationYear: new(2024)},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc := loadContract(t)
	for _, tc := range []contractCase{
		{"/v1/countries", "", 200},
		{"/v1/locations", "?q=muen&country_id=de&state_id=csc-state-1&parent_id=csc-state-1&type=city&lang=DE", 200},
	} {
		body := doc.validate(t, tc, contractRead(t, tc, data, strings.Repeat("x", 32)))
		items, ok := body["items"].([]any)
		if !ok || len(items) != 1 {
			t.Fatalf("expected one match: %v", body)
		}
		row, ok := items[0].(map[string]any)
		if !ok || tc.path == "/v1/locations" && row["name"] != "München" {
			t.Fatalf("unexpected match: %v", row)
		}
	}
}
