package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"reflect"
	"strings"
	"testing"
)

func municipalitySample(t *testing.T) io.Reader {
	t.Helper()
	sample, err := os.ReadFile("../catalogue-import/testdata/sample.csv")
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(sample)
}

func TestMunicipalitySample(t *testing.T) {
	t.Parallel()
	var output strings.Builder
	if err := run([]string{"municipalities", "-register", "3", "-geonames", "4"}, municipalitySample(t), &output); err != nil {
		t.Fatal(err)
	}
	type record struct{ Name, Locator, Observed, Revision string }
	var report struct {
		Summary map[string]int
		Groups  []struct {
			Code, Status      string
			GV100AD, GeoNames []record
		}
	}
	if err := json.Unmarshal([]byte(output.String()), &report); err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"shared": 2, "register_only": 1, "geonames_only": 2, "ambiguous": 0, "collisions": 0}
	if len(report.Groups) != 5 || !maps.Equal(report.Summary, want) {
		t.Fatalf("unexpected sample result: %s", output.String())
	}
	munich := report.Groups[1]
	if munich.Code != "09162000" || munich.Status != "shared" || len(munich.GV100AD) != 1 || len(munich.GeoNames) != 1 {
		t.Fatalf("unexpected Munich group: %+v", munich)
	}
	const name = "München, Landeshauptstadt"
	reg := record{name, "8615", "2026-11-30", "c48fc7a1832e4a9a2216ac0ac087036a9471ddde60d0534f8766e952e5157b89"}
	geo := record{name, "6559171", "2026-12-03", "105818394c11d299b30affbb115e20c9cc6981ee4d10d832a5cdb2e1f07cde70"}
	if munich.GV100AD[0] != reg || munich.GeoNames[0] != geo {
		t.Fatalf("unexpected source references: %+v", munich)
	}
}

func TestUnsuccessfulRunWritesNoReport(t *testing.T) {
	t.Parallel()
	for _, args := range []string{"-unknown", "-register 3", "-geonames 4", "-register 0 -geonames 4",
		"-register 3 -geonames 4 extra", "-register 3 -geonames 5"} {
		t.Run(args, func(t *testing.T) {
			var output strings.Builder
			err := run(strings.Fields("municipalities "+args), municipalitySample(t), &output)
			if err == nil || output.Len() != 0 {
				t.Fatalf("error = %v, stdout = %q", err, output.String())
			}
		})
	}
}

func TestOutputFailure(t *testing.T) {
	t.Parallel()
	err := run([]string{"municipalities", "-register", "3", "-geonames", "4"}, municipalitySample(t), failedOutput{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want closed pipe", err)
	}
}

type failedOutput struct{}

func (failedOutput) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestCollisionJSON(t *testing.T) {
	t.Parallel()
	digest := strings.Repeat("a", 64)
	ref := "gv100ad," + digest + ",2026-11-30,7,"
	input := "source,revision,observed,locator,code,name\n" +
		ref + "01000001,West\n" + ref + "01000002,East\n" +
		"geonames," + digest + ",2026-12-03,8,01000001,West\n"
	var output strings.Builder
	if err := run([]string{"municipalities", "-register", "1", "-geonames", "1"}, strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}
	type variant struct{ Code, Name string }
	type collision struct {
		Source, Revision, Observed, Locator string
		Variants                            []variant
	}
	var report struct {
		Collisions []collision
		Groups     []struct {
			Code, Status string
			GV100AD      []json.RawMessage
		}
	}
	if err := json.Unmarshal([]byte(output.String()), &report); err != nil {
		t.Fatal(err)
	}
	want := []collision{{"gv100ad", digest, "2026-11-30", "7", []variant{{"01000001", "West"}, {"01000002", "East"}}}}
	if !reflect.DeepEqual(report.Collisions, want) {
		t.Fatalf("collisions = %+v, want %+v", report.Collisions, want)
	}
	if len(report.Groups) != 1 || report.Groups[0].Code != "01000001" ||
		report.Groups[0].Status != "geonames_only" || len(report.Groups[0].GV100AD) != 0 {
		t.Fatalf("unexpected groups: %+v", report.Groups)
	}
}
