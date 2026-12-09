package x86

import (
	"math"
	"math/rand"
	"testing"
)

// Rechnet die Befehlsfolgen von divConstI/divConstU in Go nach und
// vergleicht mit der Division von Go (Rundung zur 0 wie TP).

func divS(x, d int32) int32 {
	ad := uint32(d)
	if d < 0 {
		ad = -ad
	}
	if k, ok := log2(ad); ok {
		t := x
		if k > 1 {
			t >>= 31
		}
		t = int32(uint32(t) >> (32 - k))
		t += x
		q := t >> k
		if d < 0 {
			q = -q
		}
		return q
	}
	m, s := magicS(d)
	hi := int32((int64(m) * int64(x)) >> 32)
	switch {
	case d > 0 && m < 0:
		hi += x
	case d < 0 && m > 0:
		hi -= x
	}
	hi >>= s
	return hi + int32(uint32(hi)>>31)
}

func divU(x, d uint32) uint32 {
	if k, ok := log2(d); ok {
		return x >> k
	}
	if d > 0x80000000 {
		if x >= d {
			return 1
		}
		return 0
	}
	m, s, add := magicU(d)
	hi := uint32((uint64(m) * uint64(x)) >> 32)
	if add {
		return ((x-hi)>>1 + hi) >> (s - 1)
	}
	return hi >> s
}

func TestDivConst(t *testing.T) {
	divisors := []int32{2, -2, 3, -3, 5, 6, 7, -7, 10, 25, 100, 125, 641, 1000, 100000, -100000,
		0x40000000, -0x40000000, math.MaxInt32, math.MinInt32, math.MinInt32 + 1, 1 << 20, 12345678}
	xs := []int32{0, 1, -1, 2, -2, 6, -6, 7, -7, 99, 100, -100, 100000, -100000, 1 << 30,
		math.MaxInt32, math.MinInt32, math.MinInt32 + 1, math.MaxInt32 - 1}
	rng := rand.New(rand.NewSource(1))
	for range 2000 {
		xs = append(xs, int32(rng.Uint32()))
	}
	for range 300 {
		d := int32(rng.Uint32())
		if d != 0 && d != 1 && d != -1 {
			divisors = append(divisors, d)
		}
	}
	for _, d := range divisors {
		for _, x := range xs {
			if got, want := divS(x, d), x/d; got != want {
				t.Fatalf("%d div %d: %d, erwartet %d", x, d, got, want)
			}
			if d > 0 {
				if got, want := divU(uint32(x), uint32(d)), uint32(x)/uint32(d); got != want {
					t.Fatalf("%d div %d (ohne Vorzeichen): %d, erwartet %d", uint32(x), d, got, want)
				}
			}
			if got, want := divU(uint32(x), uint32(d)), uint32(x)/uint32(d); got != want {
				t.Fatalf("%d div %d (ohne Vorzeichen): %d, erwartet %d", uint32(x), uint32(d), got, want)
			}
		}
	}
}
