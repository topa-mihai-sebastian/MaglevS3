package chunker

import (
	"bytes"
	"slices"
	"testing"

)

func TestSplit(t *testing.T) {
	tests := []struct {
		name  string
		size  int
		sizes []int
	}{
		{"empty", 0, nil},
		{"exact 4MiB", 4 << 20, []int{4 << 20}},
		{"10MiB", 10 << 20, []int{4 << 20, 4 << 20, 2 << 20}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bytes.NewReader(make([]byte, tt.size))
			var got []int
			err := Split(reader, func(c Chunk) error {
				got = append(got, len(c.Data))
				return nil
			})

			if err != nil {
				t.Fatalf("Split: %v", err)
			}
			if !slices.Equal(got, tt.sizes) {
				t.Fatalf("got %v, want %v", got, tt.sizes)
			}
		})
	}
}