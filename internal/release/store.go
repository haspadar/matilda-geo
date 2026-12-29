// Package release stores immutable, content-addressed catalogue manifests.
// The writer owns the directory. Readers only need read access to it.
package release

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/projection"
)

const (
	maxInput = 16 << 20
	selected = "active"
)

var validVersion = regexp.MustCompile("^r1-[0-9a-f]{64}$")

func identity(data []byte) string { return fmt.Sprintf("r1-%x", sha256.Sum256(data)) }

func build(data []byte, version string) (*catalogue.Catalogue, error) {
	var input projection.Input
	if err := json.Unmarshal(data, &input, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("decode catalogue: %w", err)
	}
	return projection.Build(version, input)
}

// Publish checks and stores one input without changing the active release.
func Publish(dir, inputPath string) (string, error) {
	data, err := readFile(filepath.Dir(inputPath), filepath.Base(inputPath), maxInput)
	if err != nil {
		return "", err
	}
	version := identity(data)
	if _, err = build(data, version); err != nil {
		return "", err
	}
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	if _, err = writer.Write(data); err != nil {
		return "", err
	}
	if err = writer.Close(); err != nil {
		return "", err
	}
	if err = install(dir, version+".json.gz", buf.Bytes(), false); err != nil {
		return "", err
	}
	if _, err = loadVersion(dir, version); err != nil {
		return "", err
	}
	return version, nil
}

// Activate validates the candidate before replacing the durable selection.
// A running server picks it up on reload.
func Activate(dir, version string) error {
	if _, err := loadVersion(dir, version); err != nil {
		return err
	}
	return install(dir, selected, []byte(version), true)
}

// Load reads the selection once. It never falls back to a different release.
func Load(dir string) (*catalogue.Catalogue, error) {
	data, err := readFile(dir, selected, 67)
	if err != nil {
		return nil, err
	}
	return loadVersion(dir, string(data))
}

func loadVersion(dir, version string) (*catalogue.Catalogue, error) {
	if !validVersion.MatchString(version) {
		return nil, errors.New("invalid release ID")
	}
	data, err := readFile(dir, version+".json.gz", maxInput+1<<20)
	if err != nil {
		return nil, err
	}
	src := bytes.NewReader(data)
	reader, err := gzip.NewReader(src)
	if err != nil {
		return nil, err
	}
	reader.Multistream(false)
	raw, err := io.ReadAll(io.LimitReader(reader, maxInput+1))
	if err = errors.Join(err, reader.Close()); err != nil {
		return nil, err
	}
	if len(raw) > maxInput || src.Len() != 0 || identity(raw) != version {
		return nil, errors.New("release integrity check failed")
	}
	return build(raw, version)
}

func readFile(dir, name string, limit int64) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	info, err := root.Lstat(name)
	if err != nil {
		return nil, errors.Join(err, root.Close())
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.Join(errors.New("expected a bounded regular file"), root.Close())
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, errors.Join(err, root.Close())
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err = errors.Join(err, f.Close(), root.Close()); err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("file exceeds release limit")
	}
	return data, nil
}
