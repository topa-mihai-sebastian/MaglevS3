package maglev

import (
	"fmt"
	"hash/fnv"
	"slices"
	"sort"
)

const TableSize = 65537

type Table struct {
	nodes []string
	slots []int
}

func New(nodes []string) *Table {
	sorted := slices.Clone(nodes)
	sort.Strings(sorted)

	t := &Table{
		sorted,
		make([]int, TableSize),
	}

	for i := range t.slots {
		t.slots[i] = -1
	}

	t.populate()
	return t
}

func (t *Table) populate() {
	n := len(t.nodes)

	if n == 0 {
		return
	}

	offsets := make([]uint64, n)
	skips := make([]uint64, n)
	next := make([]uint64, n)

	for i, name := range t.nodes {
		offsets[i], skips[i] = offsetSkip(name)
	}

	filled := 0

	for {
		for i := range t.nodes {
			c := (offsets[i] + next[i]*skips[i]) % TableSize

			for t.slots[c] != -1 {
				next[i]++
				c = (offsets[i] + next[i]*skips[i]) % TableSize
			}

			t.slots[c] = i
			next[i]++
			filled++

			if filled == TableSize {
				return
			}
		}
	}
}

func offsetSkip(name string) (offset uint64, skip uint64) {
	h1 := fnv.New64a()
	h1.Write([]byte("a" + name))
	offset = h1.Sum64() % TableSize

	h2 := fnv.New64a()
	h2.Write([]byte("b" + name))
	skip = h2.Sum64()%(TableSize-1) + 1

	return offset, skip
}

func (t *Table) Replicas(key uint64, n int) []string {
	n = min(n, len(t.nodes))
	result := make([]string, 0, n)
	seen := make([]bool, len(t.nodes))

	for a := 0; len(result) < n; a++ {
		i := t.slots[probe(key, a) % TableSize]
		if !seen[i] {
			result = append(result, t.nodes[i])
			seen[i] = true
		}
	}
	return result
}

func ShardKey(shard int) uint64 {
	h := fnv.New64a()
	h.Write([]byte(fmt.Sprintf("shard-%03d", shard)))
	return h.Sum64()
}

func probe(key uint64, a int) uint64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d/%d", a, key)
	return h.Sum64()
}
