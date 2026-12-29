package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/haspadar/matilda-geo/internal/release"
)

type pilotRelease struct {
	version, date string
}

func (s *pilotStore) checkRecovery(t *testing.T, earlier, later pilotRelease) {
	t.Helper()
	s.verifySelection(t, later)
	backup := make(map[string][]byte)
	for _, name := range []string{earlier.version + ".json.gz", later.version + ".json.gz", "active"} {
		data, err := fs.ReadFile(os.DirFS(s.dir), name)
		if err != nil {
			t.Fatal(err)
		}
		backup[name] = data
	}

	t.Run("rollback", func(t *testing.T) {
		s.rollback(t, earlier)
	})

	restored := newPilotStore(t)
	for name, data := range backup {
		if err := os.WriteFile(filepath.Join(restored.dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("restore", func(t *testing.T) {
		restored.checkRecovered(t, later)
	})
	t.Run("rollback-after-restore", func(t *testing.T) {
		restored.rollback(t, earlier)
	})
}

func (s *pilotStore) rollback(t *testing.T, earlier pilotRelease) {
	t.Helper()
	if err := release.Activate(s.dir, earlier.version); err != nil {
		t.Fatal(err)
	}
	s.checkRecovered(t, earlier)
}

func (s *pilotStore) verifySelection(t *testing.T, want pilotRelease) {
	t.Helper()
	version, err := release.VerifySelected(s.dir)
	if err != nil {
		t.Fatal(err)
	}
	if version != want.version {
		t.Fatalf("selected %s, want %s", version, want.version)
	}
}

func (s *pilotStore) checkRecovered(t *testing.T, want pilotRelease) {
	t.Helper()
	s.verifySelection(t, want)
	s.load(t)
	for _, prefix := range []string{"/v1", "/v2"} {
		t.Run(want.date+prefix, func(t *testing.T) {
			client := pilotClient{s.handler, want.version, want.date, prefix}
			client.checkCards(t)
			client.checkMembership(t)
			got := client.get(t, "/places/kiliansroda/membership?level=country&date=2024-12-31").Data
			if got.ID != "kiliansroda" || got.Level != "country" || got.Date != "2024-12-31" ||
				got.Status != "confirmed" || got.ParentID != "de" {
				t.Errorf("expected Kiliansroda in Germany on 2024-12-31, got %+v", got)
			}
			if prefix == "/v2" {
				client.checkBerlin(t)
			}
		})
	}
}
