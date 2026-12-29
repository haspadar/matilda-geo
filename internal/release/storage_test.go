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
	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
	"github.com/haspadar/matilda-geo/internal/release"
)

func synthetic(b *testing.B, count int) projection.Input {
	b.Helper()
	var in projection.Input
	if err := json.Unmarshal(fixture(b), &in); err != nil {
		b.Fatal(err)
	}
	for i := 2; i < count; i++ {
		id := fmt.Sprintf("s%05d", i)
		p, o := in.Places[1], in.Observations[1]
		p.ID, o.Subject, o.Evidence.Record = id, id, id
		o.Names = []geography.Name{{Text: "South " + id, Language: "en", Role: "label"}, {Text: "Süd " + id, Language: "de", Role: "label"}}
		in.Places = append(in.Places, p)
		in.Observations = append(in.Observations, o)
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
			var buf bytes.Buffer
			w := gzip.NewWriter(&buf)
			if _, err = w.Write(data); err != nil {
				b.Fatal(err)
			}
			if err = w.Close(); err != nil {
				b.Fatal(err)
			}
			b.Run("json", func(b *testing.B) { decodeInput(b, data, false) })
			b.Run("gzip", func(b *testing.B) { decodeInput(b, buf.Bytes(), true) })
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
	for _, q := range []catalogue.Query{
		{Operation: "countries"}, {Operation: "place", ID: "s"},
		{Operation: "membership", ID: "s", Level: "country", Date: in.Date},
		{Operation: "descendants", ID: "c", Date: in.Date},
		{Operation: "search", Q: "south s09999"}, {Operation: "search", Q: "south"},
	} {
		b.Run(q.Operation+q.Q, func(b *testing.B) {
			for b.Loop() {
				result, err := c.Read(q)
				if err != nil || (result.Detail == nil && len(result.Items) == 0) {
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
func BenchmarkDistrictExport(b *testing.B) {
	for _, count := range []int{2000, 22000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			in := synthetic(b, count)
			in.Places[1].Role = geography.Municipality
			for i := 2; i < 14; i++ {
				in.Places[i].Role = geography.District
				in.Observations[i].Relationships = []geography.Relationship{
					{Kind: "membership", Target: "s", Level: "municipality", System: in.System},
				}
			}
			c, err := projection.Build("bench", in)
			if err != nil {
				b.Fatal(err)
			}
			q := catalogue.Query{Operation: "export", ID: "s", Scope: "descendants", Role: "district", Lang: "de"}
			for b.Loop() {
				r, err := c.Read(q)
				if err != nil || len(r.Items) != 12 || r.Incomplete {
					b.Fatal("unexpected district selection", err)
				}
			}
		})
	}
}
