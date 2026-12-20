package main

import (
	"fmt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/draw"
	"math"
)

var img = image.NewRGBA(image.Rect(0, 0, 800, 354))
var face = func() font.Face {
	f, _ := opentype.Parse(gobold.TTF)
	a, _ := opentype.NewFace(f, &opentype.FaceOptions{Size: 14, DPI: 72, Hinting: font.HintingFull})
	return a
}()

const (
	white = 0xfff5dc
	gold  = 0xffcc67
	mint  = 0x70edcb
	dark  = 0x131426
	grey  = 0xb3b6d6
)

func ink(c int) *image.Uniform {
	return image.NewUniform(color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255})
}
func box(x, y, w, h, c int) {
	draw.Draw(img, image.Rect(x, y, x+w, y+h), ink(c), image.Point{}, draw.Src)
}
func label(x, y, c int, s string) {
	d := font.Drawer{Dst: img, Src: ink(c), Face: face, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

var f = fmt.Sprintf

type button struct{ x, y, w, h, id int }

var buttons []button
var open, confirm bool

func height() int {
	if open {
		return 354
	}
	return 200
}
func btn(x, y, w, id int, s string, c int) {
	buttons = append(buttons, button{x, y, w, 28, id})
	box(x, y, w, 28, 0x30314d)
	box(x, y+26, w, 2, 0x515279)
	label(x+(w-font.MeasureString(face, s).Round())/2, y+19, c, s)
}
func click(id int) {
	switch id {
	case 0:
		if g.Won {
			if confirm {
				reset()
				confirm = false
			} else {
				confirm = true
			}
		} else {
			g.Paused = !g.Paused
		}
	case 1:
		open = !open
		confirm = false
	case 2, 3, 4:
		equip(id - 2)
	case 5, 6, 7:
		upgrade(id - 5)
	}
}
func bar(x, y, w, n, total, c int) { box(x, y, w, 6, 0x38334d); box(x, y, w*n/total, 6, c) }
func sprite(x, y, k int, rows []string, p []int) {
	for j, r := range rows {
		for i, a := range r {
			if a != '.' {
				box(x+i*k, y+j*k, k, k, p[a-'0'])
			}
		}
	}
}
func scene() {
	scroll := g.Distance * 6
	moving := g.Walk < approach && g.Tick == 0 && g.Rest == 0 && !g.Won
	mx := 420
	if moving {
		mx += (approach - g.Walk) * 13
	}

	sky := [][4]int{{0x754685, 0xd46687, 0xff9276, 0xffcb82}, {0x422e77, 0x8252bb, 0xdd88d9, 0xffbcac}, {0x254375, 0x447abe, 0x77d4e4, 0xc3faf3}, {0x522448, 0x932e52, 0xe75047, 0xffa53c}, {0x211c47, 0x433470, 0x735196, 0xb55787}}[g.Stage]
	for i, c := range sky {
		box(0, 40+i*26, 800, 26, c)
	}
	for i := 0; i < 42; i++ {
		box(i*157%800, 44+i*23%39, 3, 2, white)
	}
	for y := -10; y <= 10; y++ {
		w := int(math.Sqrt(float64(100-y*y))) * 3
		box(220-w, 88+y*3, 2*w, 3, 0xffedac)
	}
	for i := 0; i < 200; i++ {
		x := i * 4
		i := i + scroll / 12
		h := int(8 + 5*math.Sin(float64(i)*.13) + 3*math.Cos(float64(i)*.25))
		box(x, 144-h*4, 4, h*4, 0x5b4069)
	}
	for i := 0; i < 34; i++ {
		x := (i*143+848-scroll/2%848)%848 - 24
		h := 6 + i*7%16
		for j := 0; j < h; j++ {
			w := (j/3 + 1) * 3
			box(x-w, 144-(h-j)*4, w*2, 4, 0x30284e)
		}
	}
	box(0, 140, 800, 20, 0x25203b)
	box(0, 140, 800, 4, 0xd88b63)
	for i := 0; i < 65; i++ {
		box((i*113+810-scroll%810)%810-8, 144+i%3*3, 7, 3, 0x65415d)
	}
	x := 325
	bob := 0
	stride := 0
	if moving {
		if g.Distance <= approach {
			x -= 7 * (approach - g.Walk)
		}
		stride = []int{0, 4, 8, 4, 0, -4, -8, -4}[g.Walk%8]
		bob = []int{3, 1, 0, 1}[g.Walk%4]
	}
	if g.Tick%8 == 4 {
		x += 24
	}
	box(x-6, 137, 62, 5, dark)
	sprite(x, 80-bob, 4, []string{"..44444....", "..4..44....", "....22222..", "...2333332.", "...23222222", "...2100100.", "...2222222.", "..4422222..", ".444112211.", "44421255112", "44.2122221.", "4...155551."}, []int{dark, 0x454576, 0x9caeda, white, 0xe53852, gold})
	for _, side := range []int{-1, 1} {
		foot := x + 21 + side*(7+stride)
		lift := 0
		if moving && side*stride < 0 {
			lift = 4
		}
		box(foot, 128-bob, 8, 12+bob-lift, 0x454576)
		box(foot, 128-bob, 8, 4, 0x9caeda)
		box(foot-1, 136-lift, 13, 4, 0x454576)
	}
	for i := 0; i < 10; i++ {
		box(x+40+i*3, 114-bob-i*3, 6, 7, white)
	}
	box(x+39, 109-bob, 14, 4, gold)
	k := 4
	if boss() {
		k = 7
	}
	y := 140 - k*10
	if moving {
		y -= []int{0, 6, 10, 12, 10, 6}[g.Walk%6]
	} else if g.Tick%8 < 3 {
		y -= 3
	}
	if !g.Won {
		c := []int{0x42dfab, 0xe9a9ff, 0x66ccff, 0xff773f, 0xea446c}[g.Stage]
		sprite(mx, y, k, []string{"..1......1..", "..11....11..", "..12222221..", ".1233222221.", "122222222221", "120022200221", "123322233221", "122222222221", ".1122222211.", "..11111111.."}, []int{dark, 0x472953, c, white})
		if boss() {
			box(mx+8, y-6, 66, 8, gold)
			for i := 0; i < 3; i++ {
				box(mx+8+i*28, y-15, 10, 10, gold)
			}
		}
	}
	if g.Tick%8 >= 4 && !g.Won {
		label(408, 87, white, f("-%d", attack()*map[bool]int{true: 2, false: 1}[g.Tick%32 >= 28]))
	}
}
func render() {
	buttons = nil
	box(0, 0, 800, 354, dark)
	scene()
	label(14, 25, gold, "SZLAK RYCERZA")
	label(166, 25, white, f("%d / 5    %s", g.Stage+1, stages[g.Stage]))
	label(398, 25, gold, f("%d zł", g.Gold))
	s := "Pauza"
	if g.Paused {
		s = "Wznów"
	}
	if g.Won {
		s = "Od nowa"
		if confirm {
			s = "Na pewno?"
		}
	}
	btn(482, 6, 104, 1, "Ekwipunek", mint)
	btn(592, 6, 108, 0, s, white)
	btn(706, 6, 38, 8, "–", white)
	btn(750, 6, 38, 9, "×", white)
	box(0, 156, 800, 44, dark)
	label(14, 176, white, f("Rycerz   •   poz. %d      %d / %d", level(), g.HP, health()))
	bar(14, 184, 212, g.HP, health(), mint)
	name := monsters[g.Stage]
	if boss() {
		name = monsters[5]
	}
	label(558, 176, white, f("%s   %d / %d", name, g.Enemy, enemyHP()))
	bar(558, 184, 226, g.Enemy, enemyHP(), 0xff627a)
	label(256, 182, grey, f("Walka %d/4", g.Kills+1))
	label(357, 182, gold, g.Log)
	if g.Won || g.Paused || g.Rest > 0 {
		box(285, 63, 230, 38, dark)
		s = "Przerwa"
		if g.Won {
			s = "Zwycięstwo!"
		} else if g.Rest > 0 {
			s = "Regeneracja…"
		}
		label(344, 88, gold, s)
	}
	if !open {
		return
	}
	box(0, 200, 800, 2, 0x42405d)
	label(14, 223, white, f("Atak %d     •     Życie %d     •     Obrona %d     •     PD %d/30", attack(), health(), stat(2), g.XP%30))
	label(494, 223, grey, "Łupy")
	label(656, 223, grey, "Kuźnia")
	for i, v := range gear {
		y := 231 + i*39
		label(14, y+19, gold, f("%s +%d", v, g.Equipped[i]))
		label(142, y+19, grey, []string{"Atak +3", "Życie +12", "Atak i obrona +1"}[i]+" za rangę")
		label(355, y+19, white, f("Kuźnia +%d", g.Forge[i]))
		if g.Bag[i] > g.Equipped[i] {
			btn(486, y, 145, i+2, f("Załóż +%d", g.Bag[i]), mint)
		} else {
			label(498, y+19, grey, "Brak lepszych")
		}
		c := gold
		if g.Gold < cost(i) {
			c = grey
		}
		btn(641, y, 145, i+5, f("Ulepsz • %d zł", cost(i)), c)
	}
}
