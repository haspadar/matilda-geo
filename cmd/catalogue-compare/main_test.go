package main

import (
	"bytes"
	"testing"
)

func TestInvalidRequests(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"csc"}, {"csc", "-input", ""}, {"csc", "-input", "dir", "extra"},
		nil, {"unknown"}, {"names"}, {"names", "-lang"}, {"names", "-other", "en"},
		{"names", "-lang", "en", "-lang", "fr"}, {"names", "-lang", "en-US"},
		{"settlements", "file"}, {"settlements", "-expanded", "file"}, {"settlements", "-expanded", "-expanded"},
	} {
		var out bytes.Buffer
		if err := run(args, nil, &out); err == nil || out.Len() != 0 {
			t.Errorf("%q: error %v and %d output bytes", args, err, out.Len())
		}
	}
}
