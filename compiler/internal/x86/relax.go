package x86

import (
	"encoding/binary"
	"fmt"
	"sort"
)

// Relaxation der Sprünge und Kürzen reservierter Bereiche (Etappe 33).
//
// Alle Sprünge beginnen kurz (rel8); wer mit den aktuellen Längen nicht
// passt, wird lang, bis sich nichts mehr ändert. Sprünge werden nur länger,
// die Schleife endet also. Danach wird der Puffer neu zusammengesetzt und
// jede gespeicherte Stelle (Marken, Fixups, Relocations) verschoben.

// relaxItem ist ein Sprung oder reservierter Bereich in Reihenfolge der
// Stelle.
type relaxItem struct {
	at   int
	jump *jumpSite
	res  *reserved
}

func (it relaxItem) oldLen() int {
	if it.jump != nil {
		return it.jump.oldLen()
	}
	return it.res.n
}

func (it relaxItem) newLen() int {
	if it.jump != nil {
		return it.jump.newLen()
	}
	return it.res.keep
}

func (a *Asm) relax() error {
	items := make([]relaxItem, 0, len(a.jumps)+len(a.reserves))
	for i := range a.jumps {
		j := &a.jumps[i]
		if a.labels[j.label] < 0 {
			return fmt.Errorf("x86: Marke %d nicht gesetzt", j.label)
		}
		items = append(items, relaxItem{at: j.at, jump: j})
	}
	for i := range a.reserves {
		r := &a.reserves[i]
		items = append(items, relaxItem{at: r.at, res: r})
	}
	sort.SliceStable(items, func(i, k int) bool { return items[i].at < items[k].at })

	// shift[i]: Summe der gesparten Bytes der Einträge vor items[i]
	shift := make([]int, len(items)+1)
	computeShift := func() {
		for i, it := range items {
			shift[i+1] = shift[i] + it.oldLen() - it.newLen()
		}
	}
	// newPos bildet eine Stelle im alten Puffer auf den neuen ab; Einträge,
	// die bei p oder dahinter beginnen, zählen nicht. Eine Stelle im
	// behaltenen Teil eines reservierten Bereichs verschiebt sich wie sein
	// Anfang, eine im gekürzten Teil landet an seinem Ende.
	newPos := func(p int) int {
		n := sort.Search(len(items), func(i int) bool { return items[i].at >= p })
		if n > 0 {
			if it := items[n-1]; it.res != nil && p < it.at+it.res.n {
				return it.at - shift[n-1] + min(p-it.at, it.res.keep)
			}
		}
		return p - shift[n]
	}
	for changed := true; changed; {
		changed = false
		computeShift()
		for i, it := range items {
			j := it.jump
			if j == nil || j.long {
				continue
			}
			end := it.at - shift[i] + 2
			if d := newPos(a.labels[j.label]) - end; d < -128 || d > 127 {
				j.long = true
				changed = true
			}
		}
	}
	computeShift()

	// neuer Puffer
	out := make([]byte, 0, len(a.B)-shift[len(items)])
	prev := 0
	for i, it := range items {
		out = append(out, a.B[prev:it.at]...)
		if j := it.jump; j != nil {
			start := it.at - shift[i]
			d := newPos(a.labels[j.label]) - (start + j.newLen())
			switch {
			case !j.long && j.isJcc:
				out = append(out, 0x70+byte(j.cond), byte(int8(d)))
			case !j.long:
				out = append(out, 0xEB, byte(int8(d)))
			case j.isJcc:
				out = append(out, 0x0F, 0x80+byte(j.cond))
				out = binary.LittleEndian.AppendUint32(out, uint32(int32(d)))
			default:
				out = append(out, 0xE9)
				out = binary.LittleEndian.AppendUint32(out, uint32(int32(d)))
			}
		} else {
			out = append(out, a.B[it.at:it.at+it.res.keep]...)
		}
		prev = it.at + it.oldLen()
	}
	out = append(out, a.B[prev:]...)

	for i, p := range a.labels {
		if p >= 0 {
			a.labels[i] = newPos(p)
		}
	}
	for i := range a.fixups {
		a.fixups[i].at = newPos(a.fixups[i].at)
	}
	for i := range a.Relocs {
		a.Relocs[i].Off = newPos(a.Relocs[i].Off)
	}
	a.B = out
	a.jumps, a.reserves = nil, nil
	return nil
}
