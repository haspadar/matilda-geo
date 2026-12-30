// Package release stores immutable, content-addressed catalogue manifests.
// The writer owns the directory. Readers only need read access to it.
package release

import (
	"bufio"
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
	MaxInputBytes = 128 << 20
	maxCompressed = MaxInputBytes + 1<<20
	selected      = "active"
)

var validVersion = regexp.MustCompile("^r1-[0-9a-f]{64}$")

func decode(r io.Reader, input *projection.Input) error {
	if err := json.UnmarshalRead(r, input, json.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("decode catalogue: %w", err)
	}
	return nil
}

// Publish checks and stores one input without changing the active release.
func Publish(dir, inputPath string) (string, error) {
	var version string
	err := install(dir, false, func(dst io.Writer) (string, error) {
		var input projection.Input
		digest := sha256.New()
		w := gzip.NewWriter(dst)
		err := readFile(filepath.Dir(inputPath), filepath.Base(inputPath), MaxInputBytes, func(src io.Reader) error {
			return decode(io.TeeReader(src, io.MultiWriter(digest, w)), &input)
		})
		if err = errors.Join(err, w.Close()); err != nil {
			return "", err
		}
		version = fmt.Sprintf("r1-%x", digest.Sum(nil))
		_, err = projection.Build(version, input)
		return version + ".json.gz", err
	})
	if err != nil {
		return "", err
	}
	if err = readArtifact(dir, version, nil); err != nil {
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
	return install(dir, true, func(w io.Writer) (string, error) {
		_, err := io.WriteString(w, version)
		return selected, err
	})
}

// Load reads the selection once. It never falls back to a different release.
func Load(dir string) (*catalogue.Catalogue, error) {
	version, err := selection(dir)
	if err != nil {
		return nil, err
	}
	return loadVersion(dir, version)
}

// VerifySelected verifies the stored bytes. Only a match against a previously
// loaded version establishes that the catalogue is also semantically valid.
func VerifySelected(dir string) (string, error) {
	version, err := selection(dir)
	if err != nil {
		return "", err
	}
	if err = readArtifact(dir, version, nil); err != nil {
		return "", err
	}
	return version, nil
}

func selection(dir string) (string, error) {
	var data []byte
	err := readFile(dir, selected, 67, func(src io.Reader) error {
		var err error
		data, err = io.ReadAll(src)
		return err
	})
	return string(data), err
}

func loadVersion(dir, version string) (*catalogue.Catalogue, error) {
	var input projection.Input
	if err := readArtifact(dir, version, &input); err != nil {
		return nil, err
	}
	return projection.Build(version, input)
}

// A nil input requests an integrity check without decoding a second snapshot.
func readArtifact(dir, version string, input *projection.Input) error {
	if !validVersion.MatchString(version) {
		return errors.New("invalid release ID")
	}
	return readFile(dir, version+".json.gz", maxCompressed, func(src io.Reader) error {
		compressed := bufio.NewReader(src)
		reader, err := gzip.NewReader(compressed)
		if err != nil {
			return err
		}
		reader.Multistream(false)
		if err = errors.Join(checkPayload(reader, version, input), reader.Close()); err != nil {
			return err
		}
		if _, err = compressed.ReadByte(); err == nil {
			return errors.New("trailing release data")
		}
		if !errors.Is(err, io.EOF) {
			return err
		}
		return nil
	})
}

func checkPayload(src io.Reader, version string, input *projection.Input) error {
	digest := sha256.New()
	raw := &io.LimitedReader{R: src, N: MaxInputBytes + 1}
	if input != nil {
		if err := decode(io.TeeReader(raw, digest), input); err != nil {
			return err
		}
	} else if _, err := io.Copy(digest, raw); err != nil {
		return err
	}
	if raw.N == 0 || fmt.Sprintf("r1-%x", digest.Sum(nil)) != version {
		return errors.New("release integrity check failed")
	}
	return nil
}

func readFile(dir, name string, limit int64, consume func(io.Reader) error) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	info, err := root.Lstat(name)
	if err != nil {
		return errors.Join(err, root.Close())
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return errors.Join(errors.New("expected a bounded regular file"), root.Close())
	}
	f, err := root.Open(name)
	if err != nil {
		return errors.Join(err, root.Close())
	}
	src := &io.LimitedReader{R: f, N: limit + 1}
	if err = errors.Join(consume(src), f.Close(), root.Close()); err != nil {
		return err
	}
	if src.N == 0 {
		return errors.New("file exceeds release limit")
	}
	return nil
}
