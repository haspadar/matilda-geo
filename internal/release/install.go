package release

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Link prevents replacement of an existing release. Only the small selector
// is replaced, by a same-directory rename after a successful file sync.
func install(dir, name string, data []byte, replace bool) (err error) {
	tmp, err := os.CreateTemp(dir, ".publish-*")
	if err != nil {
		return err
	}
	defer func() {
		if removeErr := os.Remove(tmp.Name()); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			err = errors.Join(err, removeErr)
		}
	}()
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	target := filepath.Join(dir, name)
	if replace {
		err = os.Rename(tmp.Name(), target)
	} else {
		err = os.Link(tmp.Name(), target)
		if errors.Is(err, fs.ErrExist) {
			err = nil
		}
	}
	if err != nil {
		return err
	}
	parent, err := os.OpenInRoot(dir, ".")
	if err != nil {
		return fmt.Errorf("verify published state: %w", err)
	}
	if err = errors.Join(parent.Sync(), parent.Close()); err != nil {
		return fmt.Errorf("verify published state: %w", err)
	}
	return nil
}
