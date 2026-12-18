package tpwa_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lehrcode/tpwa/compiler"
)

// ftimeProg gibt für jede Datei der Kommandozeile die Dateizeit als
// Ortszeit aus (GetFTime, UnpackTime).
const ftimeProg = `program DateiZeit;
uses Dos;
var
  F: file;
  I: Integer;
  T: LongInt;
  D: DateTime;

function Z(N: Word): string;
var
  S: string;
begin
  Str(N, S);
  if N < 10 then
    S := '0' + S;
  Z := S
end;

begin
  for I := 1 to ParamCount do
  begin
    Assign(F, ParamStr(I));
    Reset(F, 1);
    GetFTime(F, T);
    Close(F);
    UnpackTime(T, D);
    WriteLn(ParamStr(I), ' ', D.Year, '-', Z(D.Month), '-', Z(D.Day), ' ', Z(D.Hour), ':', Z(D.Min), ':', Z(D.Sec))
  end
end.
`

// posixTZif baut eine TZif-Datei (Version 2) ohne Übergänge, deren
// Fußzeile rule ist: Go rechnet damit jede Zeit nach der Regel.
func posixTZif(rule string) []byte {
	var b bytes.Buffer
	block := func() {
		b.WriteString("TZif2")
		b.Write(make([]byte, 15))
		for _, n := range []uint32{0, 0, 0, 0, 1, 4} {
			binary.Write(&b, binary.BigEndian, n)
		}
	}
	data := func() {
		b.Write([]byte{0, 0, 0, 0, 0, 0})
		b.WriteString("UTC\x00")
	}
	block()
	data()
	block()
	data()
	b.WriteString("\n" + rule + "\n")
	return b.Bytes()
}

// TestLinuxLocalTime: Ortszeit unter linux64 und linux32 je Zeitpunkt (Etappe 56)
// aus TZif-Dateien (Version 1 und 2, vor, in und nach Umstellungen, nach
// dem letzten Übergang über die Fußzeile), aus POSIX-Regeln in TZ, aus
// /etc/localtime, mit UTC_OFFSET_MIN als festem Wert und UTC bei
// ungültigem TZ. Die Erwartung rechnet das Paket time aus denselben Daten.
// Zeitpunkte nach 2038 prüfen unter linux32 die 64-Bit-Zeiten aus statx.
func TestLinuxLocalTime(t *testing.T) { forLinux(t, testLocalTime) }

func testLocalTime(t *testing.T, target compiler.Target) {
	exe := compileLinux(t, target, ftimeProg)
	zones, err := filepath.Abs(filepath.Join("testdata", "linux", "zoneinfo"))
	if err != nil {
		t.Fatal(err)
	}
	times := []string{
		"1980-01-02 12:00:00", "1985-06-15 12:00:00", "1996-10-27 00:59:58",
		"2024-03-10 06:59:58", "2024-03-10 07:00:00", "2024-03-31 00:59:58", "2024-03-31 01:00:00",
		"2024-04-06 14:59:58", "2024-04-06 15:00:00", "2024-10-05 15:29:58", "2024-10-05 15:30:00",
		"2024-10-27 00:59:58", "2024-10-27 01:00:00", "2024-11-03 05:59:58", "2024-11-03 06:00:00",
		"2037-12-31 23:59:58", "2040-07-01 12:00:00", "2040-12-24 18:00:00",
		"2099-03-29 00:59:58", "2099-03-29 01:00:00", "2107-06-30 12:00:00",
	}
	dir := t.TempDir()
	work := filepath.Join(dir, "work")
	if err := os.Mkdir(work, 0o755); err != nil {
		t.Fatal(err)
	}
	var names []string
	var stamps []time.Time
	for i, s := range times {
		ts, err := time.Parse(time.DateTime, s)
		if err != nil {
			t.Fatal(err)
		}
		name := fmt.Sprintf("f%02d", i)
		if err := os.WriteFile(filepath.Join(work, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(filepath.Join(work, name), ts, ts); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
		stamps = append(stamps, ts)
	}
	path := filepath.Join(dir, "prog")
	execMu.Lock()
	err = os.WriteFile(path, exe, 0o755)
	execMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}

	file := func(name string) *time.Location {
		data, err := os.ReadFile(name)
		if err != nil {
			return time.UTC
		}
		loc, err := time.LoadLocationFromTZData(name, data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return loc
	}
	rule := func(r string) *time.Location {
		loc, err := time.LoadLocationFromTZData(r, posixTZif(r))
		if err != nil {
			t.Fatalf("%s: %v", r, err)
		}
		return loc
	}
	z := func(n string) string { return filepath.Join(zones, n) }
	cases := []struct {
		name string
		env  []string
		loc  *time.Location
	}{
		{"berlin", []string{"TZ=:" + z("Europe/Berlin")}, file(z("Europe/Berlin"))},
		{"newyork", []string{"TZ=" + z("America/New_York")}, file(z("America/New_York"))},
		{"lordhowe", []string{"TZ=:" + z("Australia/Lord_Howe")}, file(z("Australia/Lord_Howe"))},
		{"kolkata", []string{"TZ=:" + z("Asia/Kolkata")}, file(z("Asia/Kolkata"))},
		{"version1", []string{"TZ=:" + z("Berlin.v1")}, file(z("Berlin.v1"))},
		{"posix-cet", []string{"TZ=CET-1CEST,M3.5.0,M10.5.0/3"}, rule("CET-1CEST,M3.5.0,M10.5.0/3")},
		{"posix-lhi", []string{"TZ=<+1030>-10:30<+11>-11,M10.1.0,M4.1.0"}, rule("<+1030>-10:30<+11>-11,M10.1.0,M4.1.0")},
		{"posix-est", []string{"TZ=EST5EDT,M3.2.0,M11.1.0"}, rule("EST5EDT,M3.2.0,M11.1.0")},
		{"posix-ohne-regel", []string{"TZ=EST5EDT"}, rule("EST5EDT,M3.2.0,M11.1.0")},
		{"posix-ist", []string{"TZ=IST-5:30"}, rule("IST-5:30")},
		{"posix-julian", []string{"TZ=AAA-2BBB-3:30,J60/2,300/3"}, rule("AAA-2BBB-3:30,J60/2,300/3")},
		{"posix-negativ", []string{"TZ=<-03>3<-02>,M3.5.0/-2,M10.5.0/-1"}, rule("<-03>3<-02>,M3.5.0/-2,M10.5.0/-1")},
		{"posix-fest", []string{"TZ=<+0530>-5:30"}, rule("<+0530>-5:30")},
		{"ungueltig-name", []string{"TZ=Bogus/Zone"}, time.UTC},
		{"ungueltig-regel", []string{"TZ=CET-1CEST,M3.5"}, time.UTC},
		{"leer", []string{"TZ="}, time.UTC},
		{"utc-offset-min", []string{"UTC_OFFSET_MIN=-90", "TZ=:" + z("Europe/Berlin")}, time.FixedZone("", -90*60)},
		{"localtime", nil, file("/etc/localtime")},
		{"zoneinfo-name", []string{"TZ=Europe/Berlin"}, file("/usr/share/zoneinfo/Europe/Berlin")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command(path, names...)
			cmd.Dir = work
			cmd.Env = append([]string{}, c.env...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			var want strings.Builder
			for i, ts := range stamps {
				l := ts.In(c.loc)
				if l.Year() < 1980 {
					l = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
				} else if l.Year() > 2107 {
					l = time.Date(2107, 12, 31, 23, 59, 58, 0, time.UTC)
				}
				fmt.Fprintf(&want, "%s %s\n", names[i], l.Format(time.DateTime))
			}
			if string(out) != want.String() {
				t.Errorf("Ortszeit weicht ab:\n%s", diff(want.String(), string(out)))
			}
		})
	}
}
