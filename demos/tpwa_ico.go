//go:build ignore

// tpwa_ico erzeugt das Programmsymbol der Demos (demos/tpwa.ico) und das
// Symbol der Tests (testdata/etappe30/test.ico), Etappe 30:
//
//	go run demos/tpwa_ico.go
//
// demos/tpwa.ico enthält 16×16 und 32×32 je mit 256 Farben (ab Windows 95)
// und 32 Bit mit Alphakanal (ab XP), alles BMP. test.ico enthält zwei
// BMP-Bilder und ein PNG-Bild (48×48).
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
)

// Vorlage 16×16: . durchsichtig, # Rand, b Fläche, w Schrift weiß, y Schrift gelb
var art = []string{
	"................",
	".##############.",
	".#bbbbbbbbbbbbb#",
	".#bwwwwwbyyyybb#",
	".#bbbwbbbybbbyb#",
	".#bbbwbbbybbbyb#",
	".#bbbwbbbyyyybb#",
	".#bbbwbbbybbbbb#",
	".#bbbwbbbybbbbb#",
	".#bbbbbbbbbbbbb#",
	".#bbbbbbbbbbbbb#",
	".#bbyybbbbyybbb#",
	".#bbbbyyyybbbbb#",
	".#bbbbbbbbbbbbb#",
	".##############.",
	"................",
}

var palette = map[byte]color.NRGBA{
	'#': {0x10, 0x2A, 0x5C, 0xFF},
	'b': {0x1E, 0x5A, 0xA8, 0xFF},
	'w': {0xFF, 0xFF, 0xFF, 0xFF},
	'y': {0xFF, 0xD2, 0x3C, 0xFF},
}

// index ist die Lage jeder Farbe in der Palette der 8-Bit-Bilder.
var index = map[byte]byte{'.': 0, '#': 1, 'b': 2, 'w': 3, 'y': 4}

func pixel(x, y, scale int) byte { return art[y/scale][x/scale] }

// bmp liefert ein Symbolbild als DIB: BITMAPINFOHEADER (doppelte Höhe),
// Palette (nur 8 Bit), Farbbild von unten nach oben, Maske mit 1 Bit.
func bmp(scale, bits int) []byte {
	n := 16 * scale
	var b bytes.Buffer
	le := binary.LittleEndian
	stride := (n*bits/8 + 3) &^ 3
	maskStride := (n/8 + 3) &^ 3
	hdr := make([]byte, 40)
	le.PutUint32(hdr[0:], 40)
	le.PutUint32(hdr[4:], uint32(n))
	le.PutUint32(hdr[8:], uint32(2*n))
	le.PutUint16(hdr[12:], 1)
	le.PutUint16(hdr[14:], uint16(bits))
	le.PutUint32(hdr[20:], uint32((stride+maskStride)*n))
	b.Write(hdr)
	if bits == 8 {
		pal := make([]byte, 256*4)
		for c, i := range index {
			if col, ok := palette[c]; ok {
				pal[4*int(i)], pal[4*int(i)+1], pal[4*int(i)+2] = col.B, col.G, col.R
			}
		}
		b.Write(pal)
	}
	for y := n - 1; y >= 0; y-- {
		row := make([]byte, stride)
		for x := range n {
			c := pixel(x, y, scale)
			if bits == 8 {
				row[x] = index[c]
			} else if col, ok := palette[c]; ok {
				copy(row[4*x:], []byte{col.B, col.G, col.R, col.A})
			}
		}
		b.Write(row)
	}
	for y := n - 1; y >= 0; y-- {
		row := make([]byte, maskStride)
		for x := range n {
			if pixel(x, y, scale) == '.' {
				row[x/8] |= 0x80 >> (x % 8)
			}
		}
		b.Write(row)
	}
	return b.Bytes()
}

func pngImage(scale int) []byte {
	n := 16 * scale
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			img.SetNRGBA(x, y, palette[pixel(x, y, scale)])
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}

type entry struct {
	size, bits int
	data       []byte
}

// ico setzt ICONDIR, ICONDIRENTRY je Bild und die Bilder zusammen.
func ico(entries []entry) []byte {
	le := binary.LittleEndian
	out := make([]byte, 6+16*len(entries))
	le.PutUint16(out[2:], 1)
	le.PutUint16(out[4:], uint16(len(entries)))
	for i, e := range entries {
		d := out[6+16*i:]
		d[0], d[1] = byte(e.size), byte(e.size)
		le.PutUint16(d[4:], 1)
		le.PutUint16(d[6:], uint16(e.bits))
		le.PutUint32(d[8:], uint32(len(e.data)))
		le.PutUint32(d[12:], uint32(len(out)))
		out = append(out, e.data...)
	}
	return out
}

func main() {
	demo := ico([]entry{
		{16, 8, bmp(1, 8)}, {32, 8, bmp(2, 8)},
		{16, 32, bmp(1, 32)}, {32, 32, bmp(2, 32)},
	})
	test := ico([]entry{{16, 32, bmp(1, 32)}, {32, 8, bmp(2, 8)}, {48, 32, pngImage(3)}})
	if err := os.WriteFile("demos/tpwa.ico", demo, 0o644); err != nil {
		panic(err)
	}
	if err := os.WriteFile("testdata/etappe30/test.ico", test, 0o644); err != nil {
		panic(err)
	}
}
