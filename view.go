package main

import (
	"fmt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
)

const (
	width    = 960
	compact  = 244
	expanded = 640
	white    = 0xf5f2e7
	gold     = 0xffd06a
	mint     = 0x70edc4
	dark     = 0x0d1021
	grey     = 0xadb9d6
	red      = 0xff8393
	panel    = 0x1b2037
	edge     = 0x394765
	blue     = 0x89caff
)

var img = image.NewRGBA(image.Rect(0, 0, width, expanded))
var f = fmt.Sprintf
var faces = map[int]font.Face{}
var ttf, _ = opentype.Parse(gobold.TTF)

func face(size int) font.Face {
	if faces[size] == nil {
		faces[size], _ = opentype.NewFace(ttf, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	}
	return faces[size]
}
func ink(c int) *image.Uniform {
	return image.NewUniform(color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255})
}
func box(x, y, w, h, c int) {
	x1, y1 := min(width, x+w), min(expanded, y+h)
	x = max(0, x)
	y = max(0, y)
	if x >= x1 || y >= y1 {
		return
	}
	r, g, b := byte(c>>16), byte(c>>8), byte(c)
	start := y*img.Stride + x*4
	row := img.Pix[start : start+4*(x1-x)]
	for i := 0; i < len(row); i += 4 {
		p := row[i : i+4]
		p[0], p[1], p[2], p[3] = r, g, b, 255
	}
	for j := y + 1; j < y1; j++ {
		copy(img.Pix[j*img.Stride+x*4:], row)
	}
}
func sprite(x, y, k int, rows []string, p []int) {
	for j, row := range rows {
		for i, a := range row {
			if a != '.' {
				box(x+i*k, y+j*k, k, k, p[a-'0'])
			}
		}
	}
}
func measure(n int, s string) int { return font.MeasureString(face(n), s).Round() }
func text(x, y, n, c int, s string) {
	d := font.Drawer{Dst: img, Src: ink(c), Face: face(n), Dot: fixed.P(x, y)}
	d.DrawString(s)
}
func middle(x, y, n, c int, s string) { text(x-measure(n, s)/2, y, n, c, s) }
func right(x, y, n, c int, s string)  { text(x-measure(n, s), y, n, c, s) }
func outlined(x, y, n, c int, s string) {
	for _, o := range [][2]int{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
		middle(x+o[0], y+o[1], n, dark, s)
	}
	middle(x, y, n, c, s)
}
func mix(a, b, j, total int) int {
	blend := func(k int) int { return (((a>>k)&255)*(total-j) + ((b>>k)&255)*j) / total << k }
	return blend(0) | blend(8) | blend(16)
}
func bevel(x, y, w, h, border, fill int) {
	box(x+3, y, w-6, h, border)
	box(x, y+3, w, h-6, border)
	box(x+4, y+2, w-8, h-4, fill)
	box(x+2, y+4, w-4, h-8, fill)
}
func bar(x, y, w, h, n, total, c int) {
	box(x-1, y-1, w+2, h+2, dark)
	box(x, y, w, h, 0x353c59)
	l := min(w, max(0, w*n/max(total, 1)))
	box(x, y, l, h, c)
	box(x, y, l, 1, mix(c, white, 2, 5))
}
func window(x, w int) {
	bevel(x, 256, w, 372, edge, panel)
	box(x+4, 258, w-8, 38, 0x242c47)
	box(x+4, 296, w-8, 2, edge)
	for _, z := range []int{x + 4, x + w - 8} {
		box(z, 260, 4, 4, 0x627190)
		box(z, 620, 4, 4, 0x445271)
	}
}
func heading(x int, key, s string) { icon(key, x+10, 261, 2); text(x+50, 283, 16, white, s) }
func height() int {
	if tab != 0 {
		return expanded
	}
	return compact
}

type button struct {
	x, y, w, h, id int
	hint           string
}

var buttons []button
var mouseX, mouseY = -1, -1
var hoverFor, prevID int

func hit(v button, x, y int) bool { return x >= v.x && x < v.x+v.w && y >= v.y && y < v.y+v.h }
func at(x, y int) button {
	for _, v := range buttons {
		if hit(v, x, y) {
			return v
		}
	}
	return button{}
}
func target(x, y, w, h, id int, hint string) bool {
	b := button{x, y, w, h, id, hint}
	buttons = append(buttons, b)
	return hit(b, mouseX, mouseY)
}
func tip() {
	b := at(mouseX, mouseY)
	if prevID != b.id {
		hoverFor = 0
		prevID = b.id
	}
	hoverFor++
	if b.hint == "" || hoverFor < 8 {
		return
	}
	w := measure(13, b.hint) + 20
	x := min(width-w-4, max(4, b.x+b.w/2-w/2))
	y := b.y - 33
	if y < 0 {
		y = b.y + b.h + 3
	}
	bevel(x, y, w, 28, grey, dark)
	text(x+10, y+19, 13, white, b.hint)
}
func action(x, y, w, id int, key, s string, c int, hint string) {
	bg := mix(panel, c, 1, 7)
	border := mix(panel, c, 2, 5)
	if id == 0 {
		bg = 0x242a40
		border = edge
		c = grey
	} else if target(x, y, w, 38, id, hint) {
		bg = mix(panel, c, 2, 7)
		border = c
	}
	bevel(x, y, w, 38, border, bg)
	n := 14
	if measure(n, s)+46 > w {
		n = 13
	}
	l := measure(n, s)
	if key != "" {
		l += 36
	}
	t := x + (w-l)/2
	if key != "" {
		icon(key, t, y+3, 2)
		t += 36
	}
	text(t, y+24, n, c, s)
}

func render() {
	buttons = buttons[:0]
	box(0, 0, width, height(), dark)
	if tab == mapTab {
		header()
		drawMap()
		tip()
		return
	}
	battle()
	header()
	hud()
	if tab != 0 {
		switch tab {
		case heroTab:
			character(12)
			drawPack(320)
			detail(680)
		case vaultTab:
			drawPack(12)
			drawVault(350)
			if selected == multi {
				drawSale()
			} else if selected == tidy {
				drawCleanup()
			} else {
				detail(688)
			}
		case forgeTab:
			character(12)
			drawForge()
			detail(680)
		case shopTab:
			drawShop()
		case talentsTab:
			drawTalents()
		case skillsTab:
			drawSkills()
		case legacyTab:
			drawLegacy()
		case tierTab:
			drawTiers()
		case chestTab:
			drawChests()

		}
	}
	drawCursor()
}
