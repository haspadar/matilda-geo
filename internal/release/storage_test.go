package release_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/projection"
	"github.com/haspadar/matilda-geo/internal/release"
)

func synthetic(b *testing.B, count int) projection.Input {
	b.Helper()
	var in projection.Input
	if err := json.Unmarshal(fixture(b), &in); err != nil {
		b.Fatal(err)
	}
	if len(in.Locations) != 3 || in.Locations[2].ID != "csc-1" {
		b.Fatal("expected a country, a state and a city")
	}
	for len(in.Locations) < count {
		city := in.Locations[2]
		city.ID = fmt.Sprintf("csc-%d", len(in.Locations)-1)
		city.Name = "South " + city.ID
		city.Translations = map[string]string{"de": "Süd " + city.ID}
		in.Locations = append(in.Locations, city)
	}
	return in
}

func BenchmarkStorage(b *testing.B) {
	for _, count := range []int{2000, 22000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			data, err := json.Marshal(synthetic(b, count))
			if err != nil {
				b.Fatal(err)
			}
			compressed := compressManifest(b, data)
			b.Run("json", func(b *testing.B) { decodeInput(b, data, false) })
			b.Run("gzip", func(b *testing.B) { decodeInput(b, compressed, true) })
		})
	}
}

func decodeInput(b *testing.B, data []byte, compressed bool) {
	b.Helper()
	for b.Loop() {
		var in projection.Input
		raw := data
		if compressed {
			r, err := gzip.NewReader(bytes.NewReader(data))
			if err != nil {
				b.Fatal(err)
			}
			raw, err = io.ReadAll(r)
			if err != nil {
				b.Fatal(err)
			}
			if err = r.Close(); err != nil {
				b.Fatal(err)
			}
		}
		if err := json.Unmarshal(raw, &in, json.RejectUnknownMembers(true)); err != nil {
			b.Fatal(err)
		}
		runtime.KeepAlive(in)
	}
	b.ReportMetric(float64(len(data)), "bytes/file")
}

func BenchmarkReads(b *testing.B) {
	in := synthetic(b, 22000)
	c, err := projection.Build("bench", in)
	if err != nil {
		b.Fatal(err)
	}
	for name, q := range map[string]catalogue.Filter{
		"countries": {Type: "country", Limit: 20}, "detail": {ID: "csc-1", Limit: 1},
		"exact": {Q: "south csc-9999", Limit: 20}, "broad": {Q: "south", Limit: 20},
	} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				result, err := c.Browse(q)
				if err != nil || len(result.Items) == 0 {
					b.Fatal("missing result", err)
				}
			}
		})
	}
}

func fixture(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/first.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func BenchmarkReload(b *testing.B) {
	dir := b.TempDir()
	data, err := json.Marshal(synthetic(b, 22000))
	if err != nil {
		b.Fatal(err)
	}
	activate(b, dir, publish(b, dir, data))
	previous, err := release.Load(dir)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		next, err := release.Load(dir)
		if err != nil {
			b.Fatal(err)
		}
		runtime.KeepAlive(previous)
		previous = next
	}
}

// Keep the selected branch fixed while the rest of the country grows.
func BenchmarkDistrictList(b *testing.B) {
	for _, count := range []int{2000, 22000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			in := synthetic(b, count)
			for i := 3; i < 15; i++ {
				in.Locations[i].Type = "district"
				in.Locations[i].ParentID = "csc-1"
			}
			c, err := projection.Build("bench", in)
			if err != nil {
				b.Fatal(err)
			}
			q := catalogue.Filter{ParentID: "csc-1", Type: "district", Lang: "de", Limit: 20}
			for b.Loop() {
				r, err := c.Browse(q)
				if err != nil || len(r.Items) != 12 || r.More {
					b.Fatal("unexpected district selection", err)
				}
			}
		})
	}
}
