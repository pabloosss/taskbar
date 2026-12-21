package main

import "math"

const (
	legacyTab = 900 + iota
	actOne
	actTwo
	ascend
	train
)

var skyColors = [5]int{0x9fe792, 0x42ebed, 0x9bafff, 0xff8840, 0xec6afa}

func chestRank(r, t int) int {
	if r <= 15 {
		return min(15, r+t)
	}
	return min(maxRank, r+t)
}
func trainingCost(i int) int {
	n := g.Legacy[i]
	return 250 + 125*n + 15*n*n
}
func legacyClick(id, was int) {
	switch {
	case id == legacyTab:
		choosePanel(legacyTab)
	case id >= train && id < train+3:
		i := id - train
		price := trainingCost(i)
		if g.Gold < price {
			return
		}
		old := health()
		g.Gold -= price
		g.Legacy[i]++
		adjustHP(old)
		flash(f("Dziedzictwo +%d", g.Legacy[i]))
	case id == ascend && g.Unlocked == stages:
		if was != ascend {
			prompt = ascend
			return
		}
		g.Cycle++
		g.Unlocked = 0
		g.Cleared = [stages]int{}
		visit(0)
		tab = 0
	}
}
func drawLegacy() {
	window(12, 936)
	heading(12, "crown", "Dziedzictwo")
	middle(472, 284, 15, grey, f("Kampania %d   •   Stałe premie rycerza", g.Cycle+1))
	right(924, 284, 16, gold, f("%d zł", g.Gold))
	for i, k := range []string{"sword", "heart", "shield"} {
		x := 28 + 305*i
		c := []int{gold, red, blue}[i]
		bevel(x, 311, 292, 202, edge, dark)
		icon(k, x+18, 327, 4)
		text(x+96, 351, 18, c, []string{"Arsenał", "Źródło życia", "Bastion"}[i])
		text(x+96, 378, 15, white, f("Poziom %d", g.Legacy[i]))
		d := []int{4, 30, 2}[i]
		middle(x+146, 414, 16, mint, f("%s    +%d  →  +%d", statNames[i], d*g.Legacy[i], d*(g.Legacy[i]+1)))
		id := train + i
		price := trainingCost(i)
		if g.Gold < price {
			id = 0
		}
		action(x+12, 445, 268, id, "coin", f("Ulepsz za %d zł", price), gold, "Trwała premia także w następnych kampaniach")
	}
	text(33, 547, 16, gold, "Nowa gra +   •   +25% życia i ataku wrogów, +20% złota z walk")
	text(33, 574, 14, white, "Zachowujesz poziom, sprzęt, waluty, talenty i wszystkie ulepszenia.")
	text(33, 599, 14, grey, "Od etapu 1 ponownie odkrywasz mapę. Premie sumują się co kampanię.")
	id := ascend
	s := "Nowa gra +"
	if g.Unlocked < stages {
		id = 0
		s = "Po etapie 50"
	} else if prompt == id {
		s = "Potwierdź restart"
	}
	action(716, 550, 210, id, "star", s, mint, "Rozpocznij kolejną kampanię od pierwszego etapu")
}
func starNode(n int) (int, int) {
	j := n / 5
	i := n % 5
	if j%2 == 1 {
		i = 4 - i
	}
	return 100 + i*190 + (j*33+i*7)%46, 154 + 82*j + (i*19+j*7)%23 - 11
}
func planet(cx, cy, r, c int) {
	for y := -r; y <= r; y += 2 {
		w := int(math.Sqrt(float64(r*r - y*y)))
		box(cx-w, cy+y, w*2, 2, mix(dark, c, 2+(r-y)*6/(2*r), 9))
		if (y+r)%12 == 0 {
			box(cx-w, cy+y, w*2, 2, mix(dark, c, 2, 5))
		}
	}
	for i := -r * 3 / 2; i <= r*3/2; i += 2 {
		box(cx+i, cy-i/4, 3, 3, c)
	}
}
func starMap() {
	box(16, 94, 928, 434, 0x090d23)
	for j, c := range skyColors {
		for y := 0; y < 82; y += 2 {
			box(16, 116+j*82+y, 928, 2, mix(0x090d23, c, min(y, 82-y), 195))
		}
		planet(200+j*129, 169+j*80, 31, c)
	}
	for i := 0; i < 360; i++ {
		box(18+i*151%920, 98+(i*97+i*i)%424, 2, 2, grey)
	}
	for i := 1; i < 25; i++ {
		x, y := starNode(i - 1)
		xx, yy := starNode(i)
		for j := 0; j < 20; j++ {
			box(x+(xx-x)*j/20, y+(yy-y)*j/20, 4, 4, skyColors[i/5])
		}
	}
}
func stellarScene(stage, distance, frame int) {
	w := stage/5 - 5
	c := skyColors[w]
	for y := 0; y < 136; y += 2 {
		box(0, 44+y, width, 2, mix(0x0b0c2b, c, y, 210))
	}
	for j := 0; j < 110; j++ {
		x := (j*337 + 960 - distance/14%960) % 960
		y := 46 + (j*j+31*j)%124
		box(x, y, 2, 2, white)
		if (j+frame/4)%13 == 0 {
			box(x-2, y, 6, 2, c)
			box(x, y-2, 2, 6, c)
		}
	}
	planet(642+stage%5*41, 107, 35+stage%5*4, c)
	planet(318, 84, 17, mix(c, white, 1, 2))
	for k := 0; k < 2; k++ {
		for j := 0; j < 48; j++ {
			x := (j*29+1392-distance/(4-2*k)%1392)%1392 - 45
			h := 10 + (j*59+stage*19)%72
			if k == 1 {
				h = h * 2 / 3
			}
			for y := 0; y < h; y += 3 {
				b := 3 + y/3
				box(x-b, 180-h+y, b*2, 3, mix(dark, c, 3-k*2, 8))
				box(x-b, 180-h+y, 4, 3, mix(dark, c, 5-k*2, 8))
			}
		}
	}
	box(0, 180, width, 20, dark)
	box(0, 180, width, 3, c)
	for j := 0; j < 32; j++ {
		box((j*30+960-distance%960)%960, 185, 24, 4, mix(dark, c, 1, 2))
	}
}
