package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
)

// serveArt draws the same creatures of the bestiary, by kind and coat: /art/0-3
func serveArt(rw http.ResponseWriter, r *http.Request) {
	var g, coat int
	if n, _ := fmt.Sscanf(r.PathValue("name"), "%d-%d", &g, &coat); n != 2 || g < 0 || g >= len(sprites) || coat < 0 || coat > 99 {
		http.NotFound(rw, r)
		return
	}
	rw.Header().Set("Content-Type", "image/png")
	rw.Write(portrait(g, coat, 8))
}

// portrait is a square picture of a creature, each of its pixels drawn as side by side.
func portrait(g, coat, side int) []byte {
	p := paint18(g, coat, 0, false)
	const cut = (sceneW - pixelH) / 2
	img := image.NewRGBA(image.Rect(0, 0, pixelH*side, pixelH*side))
	for y := 0; y < pixelH*side; y++ {
		for x := 0; x < pixelH*side; x++ {
			c := p[y/side][x/side+cut]
			img.Set(x, y, color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255})
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

// icns and ico wrap a 256-pixel PNG as the icon of an app on macOS and Windows.
func icon256() []byte {
	img, _ := png.Decode(bytes.NewReader(portrait(0, 0, 1)))
	big := image.NewRGBA(image.Rect(0, 0, 256, 256))
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			big.Set(x, y, img.At(x*pixelH/256, y*pixelH/256))
		}
	}
	var b bytes.Buffer
	png.Encode(&b, big)
	return b.Bytes()
}

func icns() []byte {
	p := icon256()
	var b bytes.Buffer
	b.WriteString("icns")
	binary.Write(&b, binary.BigEndian, uint32(len(p)+16))
	b.WriteString("ic08")
	binary.Write(&b, binary.BigEndian, uint32(len(p)+8))
	b.Write(p)
	return b.Bytes()
}

func ico() []byte {
	p := icon256()
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, []uint16{0, 1, 1}) // one icon
	b.Write([]byte{0, 0, 0, 0})                              // 0 means 256
	binary.Write(&b, binary.LittleEndian, []uint16{1, 32})
	binary.Write(&b, binary.LittleEndian, []uint32{uint32(len(p)), 22})
	b.Write(p)
	return b.Bytes()
}
