package main

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func readTest(t *testing.T, name string, x any) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, x); err != nil {
		t.Fatal(err)
	}
}
func TestPublishedExample(t *testing.T) {
	var task Task
	var pool Pool
	readTest(t, "task", &task)
	readTest(t, "pool", &pool)
	q, err := compile(&task, &pool)
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct {
		Label, Status string
		IDs           IDs
		G, S          int
	}
	readTest(t, "vectors", &vectors)
	if len(vectors) != 11 {
		t.Fatal("missing reference vectors")
	}
	for _, v := range vectors {
		g, _ := q.evaluate(v.IDs)
		state, s := q.verdict(g)
		if state != v.Status || g >= 0 && (g != v.G || s != v.S) {
			t.Errorf("%s got %s %d %d", v.Label, state, g, s)
		}
	}
	bins := make([]int, len(q.Hist))
	bins[0] = 1
	for i := range q.Origin {
		for j := 0; j < 256; j++ {
			if q.Origin[i] != j {
				x := q.Origin
				x[i] = j
				g, _ := q.evaluate(x)
				if g >= 0 {
					bins[g]++
				}
			}
		}
	}
	if !slices.Equal(bins, q.Hist) {
		t.Fatalf("reference mismatch %v", bins[:3])
	}
}
