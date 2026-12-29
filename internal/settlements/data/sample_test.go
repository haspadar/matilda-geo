package data_test

import (
	"testing"

	"github.com/haspadar/matilda-geo/internal/settlements/data"
)

func TestIndependentSamples(t *testing.T) {
	t.Parallel()
	sample := data.Sample()
	if len(sample) == 0 {
		t.Fatal("empty settlement sample")
	}
	sample[0] ^= 1
	if other := data.Sample(); len(other) != len(sample) || other[0] == sample[0] {
		t.Fatal("changing one sample affected another")
	}
}
