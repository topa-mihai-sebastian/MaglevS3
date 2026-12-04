package maglev

import "testing"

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
