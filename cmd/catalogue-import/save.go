package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/haspadar/matilda-geo/internal/release"
)

// Link a complete file exclusively, even when two builds race for one path.
func save(path string, manifest []byte) (err error) {
	if len(manifest) > release.MaxInputBytes {
		return fmt.Errorf("candidate exceeds %d bytes", release.MaxInputBytes)
	}
	return saveExclusive(path, manifest)
}

func saveExclusive(path string, manifest []byte) (err error) {
	file, err := os.CreateTemp(filepath.Dir(path), ".catalogue-import-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.Remove(file.Name())) }()
	_, err = file.Write(manifest)
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Link(file.Name(), path)
}
