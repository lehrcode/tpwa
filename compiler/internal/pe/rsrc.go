package pe

import (
	"encoding/binary"
	"slices"
	"unicode/utf16"
)

// SortResources ordnet Ressourcen wie im Verzeichnisbaum von .rsrc: nach
// Typ, Name und Sprache, in jeder Ebene erst die benannten Einträge
// (aufsteigend ohne Rücksicht auf Groß-/Kleinschreibung bei ASCII), dann die
// nummerierten (aufsteigend).
func SortResources(res []Resource) {
	slices.SortStableFunc(res, func(a, b Resource) int {
		if c := lessID(a.Type, b.Type); c != 0 {
			return c
		}
		if c := lessID(a.Name, b.Name); c != 0 {
			return c
		}
		return int(a.Lang) - int(b.Lang)
	})
}

// SameResource meldet, ob a und b dieselbe Ressource bezeichnen (Typ, Name,
// Sprache).
func SameResource(a, b Resource) bool {
	return sameID(a.Type, b.Type) && sameID(a.Name, b.Name) && a.Lang == b.Lang
}

// rsrcNode ist ein Knoten des Ressourcenbaums: Verzeichnis (kids) oder
// Blatt (res).
type rsrcNode struct {
	id   ResID
	kids []*rsrcNode
	res  *Resource
	off  int // Lage des Verzeichnisses bzw. des Datenblatts in .rsrc
}

// buildRsrc legt den Abschnitt .rsrc für die nach SortResources geordneten
// Ressourcen res an der Adresse rva an: zuerst alle Verzeichnisse (Typ →
// Name → Sprache, IMAGE_RESOURCE_DIRECTORY mit
// IMAGE_RESOURCE_DIRECTORY_ENTRY), dann die Blätter
// (IMAGE_RESOURCE_DATA_ENTRY), die Namen (IMAGE_RESOURCE_DIR_STRING_U) und
// zuletzt die Daten, jeweils auf 8 Byte ausgerichtet. Die Größe hängt nicht
// von rva ab.
func buildRsrc(res []Resource, rva uint32) []byte {
	root := &rsrcNode{}
	for i := range res {
		r := &res[i]
		t := child(root, r.Type)
		n := child(t, r.Name)
		n.kids = append(n.kids, &rsrcNode{id: ResID{Num: r.Lang}, res: r})
	}
	// Verzeichnisse in Breitensuche ablegen, damit jede Ebene zusammenliegt
	off := 0
	var dirs []*rsrcNode
	level := []*rsrcNode{root}
	for len(level) > 0 {
		var next []*rsrcNode
		for _, d := range level {
			d.off = off
			off += 16 + 8*len(d.kids)
			dirs = append(dirs, d)
			for _, k := range d.kids {
				if k.res == nil {
					next = append(next, k)
				}
			}
		}
		level = next
	}
	var leaves []*rsrcNode
	for _, d := range dirs {
		for _, k := range d.kids {
			if k.res != nil {
				leaves = append(leaves, k)
			}
		}
	}
	for _, l := range leaves {
		l.off = off
		off += 16
	}
	// Namen, jeder höchstens einmal
	strAt := off
	names := map[string]int{}
	var strs []byte
	le := binary.LittleEndian
	for _, d := range dirs {
		for _, k := range d.kids {
			if !k.id.IsName() {
				continue
			}
			if _, ok := names[k.id.Name]; ok {
				continue
			}
			names[k.id.Name] = off + len(strs)
			u := utf16.Encode([]rune(k.id.Name))
			strs = le.AppendUint16(strs, uint16(len(u)))
			for _, c := range u {
				strs = le.AppendUint16(strs, c)
			}
		}
	}
	off += len(strs)
	dataAt := make([]int, len(leaves))
	for i, l := range leaves {
		off = (off + 7) &^ 7
		dataAt[i] = off
		off += len(l.res.Data)
	}
	out := make([]byte, off)
	copy(out[strAt:], strs)
	for _, d := range dirs {
		var named, numbered uint16
		for _, k := range d.kids {
			if k.id.IsName() {
				named++
			} else {
				numbered++
			}
		}
		le.PutUint16(out[d.off+12:], named)
		le.PutUint16(out[d.off+14:], numbered)
		for i, k := range d.kids {
			e := out[d.off+16+8*i:]
			if k.id.IsName() {
				le.PutUint32(e, 0x80000000|uint32(names[k.id.Name]))
			} else {
				le.PutUint32(e, uint32(k.id.Num))
			}
			if k.res == nil {
				le.PutUint32(e[4:], 0x80000000|uint32(k.off))
			} else {
				le.PutUint32(e[4:], uint32(k.off))
			}
		}
	}
	for i, l := range leaves {
		le.PutUint32(out[l.off:], rva+uint32(dataAt[i]))
		le.PutUint32(out[l.off+4:], uint32(len(l.res.Data)))
		copy(out[dataAt[i]:], l.res.Data)
	}
	return out
}

// child liefert das Unterverzeichnis id von d und legt es bei Bedarf an; die
// Ressourcen kommen geordnet, also genügt der Vergleich mit dem letzten.
func child(d *rsrcNode, id ResID) *rsrcNode {
	if n := len(d.kids); n > 0 && sameID(d.kids[n-1].id, id) {
		return d.kids[n-1]
	}
	k := &rsrcNode{id: id}
	d.kids = append(d.kids, k)
	return k
}
