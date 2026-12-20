package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
)

// Row is the public IDX32-I64 linear inequality. The wire bias is a quoted
// decimal to avoid binary64 precision loss when intermediaries read the JSON.
type Row struct {
	B int64
	A [64]int64
}

func (r *Row) UnmarshalJSON(src []byte) error {
	if len(src) < 2 || src[0] != '[' || src[len(src)-1] != ']' {
		return errors.New("bad constraint")
	}
	words := bytes.Split(src[1:len(src)-1], []byte{','})
	if len(words) != 65 {
		return fmt.Errorf("constraint width %d", len(words))
	}
	var bias string
	if err := json.Unmarshal(words[0], &bias); err != nil {
		return err
	}
	v, err := strconv.ParseInt(bias, 10, 64)
	if err != nil {
		return err
	}
	r.B = v
	for i, w := range words[1:] {
		a, err := strconv.ParseInt(string(bytes.TrimSpace(w)), 10, 64)
		if err != nil {
			return err
		}
		r.A[i] = a
	}
	return nil
}

type Task struct {
	Network   string
	Objective string
	Profile   string
	Mode      string
	RoundID   string `json:"round_id"`
	TaskID    string `json:"task_id"`
	PoolID    string `json:"pool_id"`
	Slots     []int
	Anchor    []int
	Budget    int64
	Protect   []Row
	Groups    [][]Row `json:"gain_groups"`
	Hist      []int
	P         int
}
type Pool struct {
	GroupIDs []uint64 `json:"group_ids"`
	Fraction int      `json:"fraction_bits"`
	PoolID   string   `json:"pool_id"`
	Groups   [][]int64
}
type IDs [32]int
type Problem struct {
	*Task
	Origin IDs
	Delta  [32][256]int64
	Rank   []int
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
func (q *Problem) safe(r Row) bool {
	if r.B == math.MinInt64 {
		return false
	}
	limit := (math.MaxInt64 - abs(r.B)) / q.Budget
	for _, a := range r.A {
		if a > limit || a < -limit {
			return false
		}
	}
	return true
}
func compile(t *Task, pool *Pool) (*Problem, error) {
	if t.Profile != "IDX32-I64" || t.PoolID != pool.PoolID || len(t.Anchor) != 32 || len(t.Slots) != 32 ||
		t.Budget < 1 || t.P < 1 || t.P > 255 || len(t.Groups) == 0 || len(t.Hist) != len(t.Groups)+1 {
		return nil, errors.New("invalid task parameters")
	}
	q := &Problem{Task: t, Rank: make([]int, len(t.Hist))}
	for i, j := range t.Slots {
		a := t.Anchor[i]
		if j < 0 || j >= len(pool.Groups) || len(pool.Groups[j]) != 256 || a < 0 || a > 255 {
			return nil, errors.New("bad slot")
		}
		q.Origin[i] = a
		values := pool.Groups[j]
		for k, w := range values {
			if w > math.MaxInt64/128 || w < -math.MaxInt64/128 {
				return nil, errors.New("out of range pool")
			}
			q.Delta[i][k] = w - values[a]
		}
	}
	sum := 0
	for _, v := range t.Hist {
		if v < 0 || v > 8161 {
			return nil, errors.New("invalid histogram")
		}
		sum += v
	}
	if sum < 1 || sum > 8161 || t.Hist[0] == 0 {
		return nil, errors.New("invalid reference set")
	}
	prior := 0
	for g, n := range t.Hist {
		q.Rank[g] = 255 * prior / sum
		prior += n
	}
	for i := range t.Protect {
		if !q.safe(t.Protect[i]) || t.Protect[i].B <= 0 {
			return nil, errors.New("invalid guard")
		}
	}
	for _, group := range t.Groups {
		if len(group) == 0 {
			return nil, errors.New("empty group")
		}
		for _, r := range group {
			if !q.safe(r) {
				return nil, errors.New("integer range exceeded")
			}
		}
	}
	if g, _ := q.evaluate(q.Origin); g != 0 {
		return nil, errors.New("anchor already scores")
	}
	return q, nil
}

type changes struct {
	n     int
	index [32]int
	value [32]int64
}

func (d *changes) margin(r *Row) int64 {
	b := r.B
	for j := 0; j < d.n; j++ {
		b += r.A[d.index[j]] * d.value[j]
	}
	return b
}

// The second return value is only a local search heuristic. Official ranking
// depends solely on number of complete groups, then lexicographic IDs.
func (q *Problem) evaluate(x IDs) (int, float64) {
	var d changes
	left := q.Budget
	for i, k := range x {
		if k < 0 || k > 255 {
			return -2, 0
		}
		v := q.Delta[i][k]
		if v == 0 {
			continue
		}
		idx := i
		if v < 0 {
			idx += 32
			v = -v
		}
		left -= v
		if left < 0 {
			return -2, 0
		}
		d.index[d.n] = idx
		d.value[d.n] = v
		d.n++
	}
	for i := range q.Protect {
		if d.margin(&q.Protect[i]) <= 0 {
			return -1, 0
		}
	}
	g := 0
	var near float64
	for _, h := range q.Groups {
		worst := int64(math.MaxInt64)
		for j := range h {
			worst = min(worst, d.margin(&h[j]))
		}
		if worst > 0 {
			g++
		} else {
			scale := float64(q.Budget) * 100000
			near += scale / (scale - float64(worst))
		}
	}
	return g, near
}
func (q *Problem) verdict(g int) (string, int) {
	switch g {
	case -2:
		return "DOMAIN", 0
	case -1:
		return "PROTECTED", 0
	case 0:
		return "NO_GAIN", 0
	}
	s := q.Rank[g]
	if s < q.P {
		return "BELOW_P", s
	}
	return "QUALIFIED", s
}
func earlier(x, y IDs) bool {
	for j := range x {
		if x[j] != y[j] {
			return x[j] < y[j]
		}
	}
	return false
}
