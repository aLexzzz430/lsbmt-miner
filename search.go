package main

import (
	"context"
	"math"
	"math/rand/v2"
	"slices"
	"time"
)

type result struct {
	ids   IDs
	g     int
	tried int
}
type plane struct {
	a [64]float64
	b float64
}

func unit(row Row, budget int64) plane {
	var norm float64
	for _, v := range row.A {
		norm += float64(v) * float64(v)
	}
	norm = math.Max(math.Sqrt(norm), 1)
	p := plane{b: float64(row.B) / float64(budget) / norm}
	for j, v := range row.A {
		p.a[j] = float64(v) / norm
	}
	return p
}

// Candidate generator only. All scoring and admission use exact integers.
func (q *Problem) search(ctx context.Context, until time.Time) result {
	best := result{ids: q.Origin}
	guards := make([]plane, len(q.Protect))
	for i, r := range q.Protect {
		guards[i] = unit(r, q.Budget)
	}
	var cap [64]float64
	ordered := true
	for i := range q.Delta {
		if !slices.IsSorted(q.Delta[i][:]) {
			ordered = false
		}
		cap[i] = float64(q.Delta[i][255]) / float64(q.Budget)
		cap[i+32] = -float64(q.Delta[i][0]) / float64(q.Budget)
	}
	expired := func() bool { return ctx.Err() != nil || !time.Now().Before(until) }
	consider := func(x IDs) (int, float64) {
		g, n := q.evaluate(x)
		best.tried++
		if g > best.g || (g == best.g && earlier(x, best.ids)) {
			best.ids = x
			best.g = g
		}
		return g, n
	}
	for j := range q.Origin {
		if expired() {
			return best
		}
		x := q.Origin
		for n := 0; n < 256; n++ {
			x[j] = n
			consider(x)
		}
	}
	for !expired() {
		for _, gi := range rand.Perm(len(q.Groups)) {
			if expired() {
				return best
			}
			seed := best.ids
			if ordered {
				rows := append(guards[:len(guards):len(guards)], unit(q.Groups[gi][0], q.Budget))
				for _, r := range q.Groups[gi][1:] {
					rows = append(rows, unit(r, q.Budget))
				}
				var x [64]float64
				if rand.IntN(3) != 0 {
					for i, z := range seed {
						v := q.Delta[i][z]
						if v < 0 {
							i += 32
							v = -v
						}
						x[i] = float64(v) / float64(q.Budget)
					}
				}
				var target [64]float64
				highest := math.Inf(-1)
				threshold := 0.00025 + rand.Float64()*.0035
				for iter := 0; iter < 110; iter++ {
					if iter%8 == 0 && expired() {
						return best
					}
					worst := math.Inf(1)
					var active *plane
					for r := range rows {
						p := &rows[r]
						margin := p.b
						for i, val := range x {
							margin += val * p.a[i]
						}
						if margin < worst {
							worst = margin
							active = p
						}
					}
					if worst > highest {
						target = x
						highest = worst
					}
					if worst >= threshold {
						break
					}
					step := 1.65 * (threshold - worst)
					sum := 0.
					for j, v := range x {
						x[j] = min(cap[j], max(0., v+step*active.a[j]))
						sum += x[j]
					}
					if sum > .975 {
						y := x
						slices.Sort(y[:])
						s := 0.
						sub := 0.
						for j := 63; j >= 0; j-- {
							s += y[j]
							sub = max(sub, (s-.975)/float64(64-j))
						}
						for j, v := range x {
							x[j] = max(0., v-sub)
						}
					}
				}
				var center [32]float64
				for i := range center {
					d := (target[i] - target[i+32]) * float64(q.Budget)
					a := q.Delta[i][:]
					n, _ := slices.BinarySearch(a, int64(math.Ceil(d)))
					if n == 0 {
						center[i] = 0
					} else if n >= 256 {
						center[i] = 255
					} else {
						center[i] = float64(n-1) + (d-float64(a[n-1]))/float64(a[n]-a[n-1])
					}
				}
				top := -1
				var slack float64
				for t := 0; t < 128; t++ {
					var cand IDs
					for j, v := range center {
						x := int(math.Round(v))
						if t > 0 {
							x = int(v + rand.Float64())
						}
						if t > 63 && rand.IntN(10) == 0 {
							x += rand.IntN(5) - 2
						}
						cand[j] = max(0, min(255, x))
					}
					g, near := consider(cand)
					if g > top || g == top && near > slack {
						seed = cand
						top = g
						slack = near
					}
				}
			}
			if rand.IntN(4) == 0 {
				seed = q.Origin
			}
			high, tie := consider(seed)
			for t := 0; t < 1024; t++ {
				if t%64 == 0 && expired() {
					return best
				}
				cand := seed
				for n := 1 + rand.IntN(6); n > 0; n-- {
					j := rand.IntN(32)
					span := 1 << rand.IntN(5)
					cand[j] = min(255, max(0, cand[j]+rand.IntN(2*span+1)-span))
				}
				g, near := consider(cand)
				if g > high || g == high && near > tie {
					seed = cand
					high = g
					tie = near
				}
			}
		}
	}
	return best
}
