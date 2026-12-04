package compiler

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/lehrcode/tpwa/compiler/internal/lexer"
	"github.com/lehrcode/tpwa/compiler/internal/pe"
	"github.com/lehrcode/tpwa/compiler/internal/source"
)

// defaultMaxResourceBytes ist die Voreinstellung von Limits.MaxResourceBytes.
const defaultMaxResourceBytes = 16 << 20

// resourceRef ist eine Ressourcen-Direktive mit dem Loader der Datei, in der
// sie steht (Programm, Unit oder eingebettete Laufzeit).
type resourceRef struct {
	lexer.Resource
	loader *source.Loader
}

func addResources(refs []resourceRef, lx *lexer.Lexer, l *source.Loader) []resourceRef {
	for _, r := range lx.Resources() {
		refs = append(refs, resourceRef{r, l})
	}
	return refs
}

// resEntry ist eine Ressource mit ihrer Herkunft. exclusive kennzeichnen
// das Symbol aus {$ICON} und das Manifest: Sie stoßen mit einer
// gleichnamigen Ressource jeder Sprache zusammen.
type resEntry struct {
	pe.Resource
	pos       source.Pos
	exclusive bool
	icon      *pe.Icon // Gruppe aus {$ICON}: Data folgt nach Vergabe der Nummern
	images    []int    // Lage der zugehörigen RT_ICON-Einträge in der Liste
}

// loadResources liest die Dateien aus {$R}, {$ICON} und {$MANIFEST}
// (Etappe 30), zerlegt sie und liefert die Ressourcen der .exe sortiert.
// Fehler: 14/15 (Dateiname), 905 (Grenze), 914 (ungültige Datei), 915
// (doppelte Ressource).
func loadResources(refs []resourceRef, maxBytes int) ([]pe.Resource, error) {
	if maxBytes == 0 {
		maxBytes = defaultMaxResourceBytes
	}
	total := 0
	var list []resEntry
	usedIcons := map[uint16]bool{}
	for _, r := range refs {
		found, err := r.loader.Resolve(r.Name, r.Dir)
		if err != nil {
			if source.IsInvalidName(err) {
				return nil, source.Errorf(r.Pos, source.ErrInvalidFileName, "%s", r.Name)
			}
			return nil, source.Errorf(r.Pos, source.ErrFileNotFound, "%s", r.Name)
		}
		if st, err := fs.Stat(r.loader.FS, found); err == nil {
			total += int(min(st.Size(), 1<<40))
		}
		if maxBytes > 0 && total > maxBytes {
			return nil, source.Errorf(r.Pos, source.ErrSourceTooLarge, "%s", tooMuch(maxBytes))
		}
		data, err := fs.ReadFile(r.loader.FS, found)
		if err != nil {
			return nil, source.Errorf(r.Pos, source.ErrFileNotFound, "%s: %v", r.Name, err)
		}
		bad := func(err error) error {
			reason := strings.TrimPrefix(err.Error(), pe.ErrInvalidResource.Error()+": ")
			return source.Errorf(r.Pos, source.ErrInvalidResource, "%s: %s", r.Name, reason)
		}
		switch r.Kind {
		case lexer.ResFile:
			res, err := pe.ParseRes(data)
			if err != nil {
				return nil, bad(err)
			}
			for _, x := range res {
				x.Source = r.Name
				list = append(list, resEntry{Resource: x, pos: r.Pos})
				if !x.Type.IsName() && x.Type.Num == pe.RTIcon && !x.Name.IsName() {
					usedIcons[x.Name.Num] = true
				}
			}
		case lexer.ResIcon:
			ic, err := pe.ParseIcon(data)
			if err != nil {
				return nil, bad(err)
			}
			group := resEntry{Resource: pe.Resource{Type: pe.ResID{Num: pe.RTGroupIcon}, Name: pe.ResID{Name: "MAINICON"},
				Source: r.Name}, pos: r.Pos, exclusive: true, icon: ic}
			for _, img := range ic.Images {
				group.images = append(group.images, len(list))
				list = append(list, resEntry{Resource: pe.Resource{Type: pe.ResID{Num: pe.RTIcon}, Data: img, Source: r.Name}, pos: r.Pos})
			}
			list = append(list, group)
		case lexer.ResManifest:
			if err := pe.CheckManifest(data); err != nil {
				return nil, bad(err)
			}
			list = append(list, resEntry{Resource: pe.Resource{Type: pe.ResID{Num: pe.RTManifest}, Name: pe.ResID{Num: 1},
				Data: data, Source: r.Name}, pos: r.Pos, exclusive: true})
		}
	}
	// Nummern der Bilder aus {$ICON}: fortlaufend ab der kleinsten freien,
	// ohne die Symbole aus .res-Dateien
	next := uint16(1)
	for i := range list {
		g := &list[i]
		if g.icon == nil {
			continue
		}
		ids := make([]uint16, len(g.images))
		for k, at := range g.images {
			for usedIcons[next] {
				next++
			}
			ids[k] = next
			usedIcons[next] = true
			list[at].Name = pe.ResID{Num: next}
		}
		g.Data = g.icon.Group(ids)
	}
	// doppelte Einträge
	type key struct {
		typ, name string
		lang      uint16
	}
	idKey := func(id pe.ResID) string {
		if id.IsName() {
			return "$" + strings.ToUpper(id.Name)
		}
		return fmt.Sprint(id.Num)
	}
	exact := map[key]*resEntry{}
	byName := map[key]*resEntry{} // Sprache 0: erster Eintrag je Typ und Name
	out := make([]pe.Resource, 0, len(list))
	for i := range list {
		e := &list[i]
		k := key{idKey(e.Type), idKey(e.Name), e.Lang}
		kn := key{k.typ, k.name, 0}
		prev := exact[k]
		if p, ok := byName[kn]; prev == nil && ok && (e.exclusive || p.exclusive) {
			prev = p
		}
		if prev != nil {
			lang := ""
			if e.Lang != 0 || prev.Lang != 0 {
				lang = fmt.Sprintf(", languages %d and %d", prev.Lang, e.Lang)
			}
			return nil, source.Errorf(e.pos, source.ErrDuplicateResource, "%s %s from %s, already from %s at %s%s",
				pe.TypeString(e.Type), e.Name, e.Source, prev.Source, prev.pos, lang)
		}
		exact[k] = e
		if _, ok := byName[kn]; !ok || e.exclusive {
			byName[kn] = e
		}
		out = append(out, e.Resource)
	}
	pe.SortResources(out)
	return out, nil
}

func tooMuch(max int) string {
	if max%(1<<20) == 0 {
		return fmt.Sprintf("more than %d MB of resources", max>>20)
	}
	return fmt.Sprintf("more than %d bytes of resources", max)
}
