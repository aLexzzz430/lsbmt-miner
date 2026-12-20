package main

import "testing"

func TestGenesis(t *testing.T) {
	for _, v := range [][3]int64{{0, -32517, 32521}, {1054687499, -32616, 32645}, {1054610701, -32624, 32530}} {
		if poolQ(uint64(v[0]), 0) != v[1] || poolQ(uint64(v[0]), 255) != v[2] {
			t.Fatal("pool mapping", v[0])
		}
	}
}
