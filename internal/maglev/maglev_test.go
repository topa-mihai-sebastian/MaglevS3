package maglev

import (
	"math"
	"testing"
)

func TestBalanced(t *testing.T) {
	tbl := New([]string{"node-a", "node-b", "node-c", "node-d"})

	counts := make([]int, 4)
	for _, i := range tbl.slots {
		counts[i]++
	}

	want := TableSize / 4
	for i, c := range counts {
		diff := c - want
		if diff < 0 {
			diff = -diff
		}
		if diff > int(0.05*float64(want)) {
			t.Errorf("node %d has %d slots, want ~%d", i, c, want)
		}
	}
}

func TestReplicasDistinct(t *testing.T) {
	tbl := New([]string{"node-a", "node-b", "node-c", "node-d"})

	for key := 0; key < 1000; key++ {
		r := tbl.Replicas(uint64(key), 3)
		if len(r) != 3 {
			t.Fatalf("key %d: got %d replicas", key, len(r))
		}

		seen := map[string]bool{}
		for _, node := range r {
			if seen[node] {
				t.Fatalf("key %d: duplicate %s in %v", key, node, r)
			}
			seen[node] = true
		}
	}
}

func TestReplicasBalanced(t *testing.T) {
	tbl := New([]string{"node-a", "node-b", "node-c", "node-d"})
	counts := map[string]int{}
	for k := 0; k < TableSize; k++ {
		for _, n := range tbl.Replicas(uint64(k), 3) {
			counts[n]++
		}
	}
	// pentru fiecare nod vrem 3 / 4 din chei
	want := TableSize * 3 / 4
	for _, n := range tbl.nodes {
		diff := math.Abs(float64(counts[n] - want))
		if diff > 0.05*float64(want) {
			t.Errorf("%s in %d keys, want ~%d", n, counts[n], want)
		}
	}
}
