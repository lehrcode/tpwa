package amd64

import (
	"math"
	"math/bits"
	"math/rand"
	"testing"
)

// Rechnet die Befehlsfolgen von divConstS/divConstU in Go nach (32 und 64
// Bit) und vergleicht mit der Division von Go (Rundung zur 0 wie TP).

// mulHiS ist die obere Hälfte des Produkts mit Vorzeichen (imul r64).
func mulHiS(m, x int64) int64 {
	hi, _ := bits.Mul64(uint64(m), uint64(x))
	if m < 0 {
		hi -= uint64(x)
	}
	if x < 0 {
		hi -= uint64(m)
	}
	return int64(hi)
}

func divS64(x, d int64) int64 {
	ad := uint64(d)
	if d < 0 {
		ad = -ad
	}
	if k, ok := log2(ad); ok {
		t := x
		if k > 1 {
			t >>= 63
		}
		t = int64(uint64(t) >> (64 - k))
		t += x
		q := t >> k
		if d < 0 {
			q = -q
		}
		return q
	}
	m, s := magicS(d, 64)
	hi := mulHiS(m, x)
	switch {
	case d > 0 && m < 0:
		hi += x
	case d < 0 && m > 0:
		hi -= x
	}
	hi >>= s
	return hi + int64(uint64(hi)>>63)
}

func divS32(x, d int32) int32 {
	ad := uint64(uint32(d))
	if d < 0 {
		ad = uint64(uint32(-d))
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
	m64, s := magicS(int64(d), 32)
	m := int32(m64)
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

func divU64(x, d uint64) uint64 {
	if k, ok := log2(d); ok {
		return x >> k
	}
	m, s, add := magicU(d, 64)
	hi, _ := bits.Mul64(m, x)
	if add {
		return ((x-hi)>>1 + hi) >> (s - 1)
	}
	return hi >> s
}

func divU32(x, d uint32) uint32 {
	if k, ok := log2(uint64(d)); ok {
		return x >> k
	}
	if d > 0x80000000 {
		if x >= d {
			return 1
		}
		return 0
	}
	m64, s, add := magicU(uint64(d), 32)
	m := uint32(m64)
	hi := uint32((uint64(m) * uint64(x)) >> 32)
	if add {
		return ((x-hi)>>1 + hi) >> (s - 1)
	}
	return hi >> s
}

func TestDivConst32(t *testing.T) {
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
			if got, want := divS32(x, d), x/d; got != want {
				t.Fatalf("%d div %d: %d, erwartet %d", x, d, got, want)
			}
			if got, want := divU32(uint32(x), uint32(d)), uint32(x)/uint32(d); got != want {
				t.Fatalf("%d div %d (ohne Vorzeichen): %d, erwartet %d", uint32(x), uint32(d), got, want)
			}
		}
	}
}

// TestDivConst64 prüft die magischen Zahlen für 64 Bit gegen bits.Mul64,
// auch für Divisoren, die der Codegenerator nicht so übersetzt (ab 2^31).
func TestDivConst64(t *testing.T) {
	divisors := []int64{2, -2, 3, -3, 5, 6, 7, -7, 10, 25, 100, 125, 641, 1000, 100000, -100000,
		1000000007, 0x40000000, -0x40000000, math.MaxInt32, math.MinInt32, 1 << 40, -(1 << 40),
		math.MaxInt64, math.MinInt64, math.MinInt64 + 1, 1e18, 12345678901234}
	xs := []int64{0, 1, -1, 2, -2, 6, -6, 7, -7, 99, 100, -100, 100000, -100000, 1 << 62,
		math.MaxInt64, math.MinInt64, math.MinInt64 + 1, math.MaxInt64 - 1, math.MaxInt32, math.MinInt32}
	rng := rand.New(rand.NewSource(1))
	for range 2000 {
		xs = append(xs, int64(rng.Uint64()))
	}
	for range 300 {
		d := int64(rng.Uint64())
		if rng.Intn(2) == 0 {
			d >>= rng.Intn(63) // auch kleine Divisoren
		}
		if d != 0 && d != 1 && d != -1 {
			divisors = append(divisors, d)
		}
	}
	for _, d := range divisors {
		for _, x := range xs {
			if got, want := divS64(x, d), x/d; got != want {
				t.Fatalf("%d div %d: %d, erwartet %d", x, d, got, want)
			}
			if ud := uint64(d); ud > 1 {
				if got, want := divU64(uint64(x), ud), uint64(x)/ud; got != want {
					t.Fatalf("%d div %d (ohne Vorzeichen): %d, erwartet %d", uint64(x), ud, got, want)
				}
			}
		}
	}
}
