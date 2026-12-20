package main

// 0 denotes an empty cell. Each rank has three distinct items.
var selected int

func loot(i, r int) {
	code := (r-1)*3 + i + 1
	if g.Equipped[i] == r {
		return
	}
	for _, v := range g.Pack {
		if v == code {
			return
		}
	}
	for j, v := range g.Pack {
		if v == 0 {
			g.Pack[j] = code
			return
		}
	}
}
func wear(j int) {
	code := g.Pack[j]
	if code == 0 {
		return
	}
	i, r := (code-1)%3, (code+2)/3
	old := g.Equipped[i]
	g.Equipped[i] = r
	g.Pack[j] = 0
	if old > 0 {
		g.Pack[j] = (old-1)*3 + i + 1
	}
	g.HP = min(g.HP, health())
	selected = i
	g.Log = "Założono: " + gear[i]
}
func equip(i int) {
	best := g.Equipped[i]
	slot := -1
	for j, v := range g.Pack {
		if v > 0 && (v-1)%3 == i && (v+2)/3 > best {
			best = (v + 2) / 3
			slot = j
		}
	}
	if slot >= 0 {
		wear(slot)
	}
}
func inventoryClick(id int) {
	switch {
	case id >= 10 && id < 28:
		selected = id - 10
	case id == 30 && selected >= 3:
		wear(selected - 3)
	case id == 31 && selected >= 3:
		j := selected - 3
		v := g.Pack[j]
		if v > 0 {
			g.Gold += 3 * ((v + 2) / 3)
			g.Pack[j] = 0
			selected = (v - 1) % 3
		}
	case id == 32 && selected < 3:
		upgrade(selected)
	case id == 33:
		for i := range gear {
			equip(i)
		}
	}
}

var colors = []int{grey, 0x8fe498, 0x72caff, 0xc799ff, 0xff916a, gold}
var icons = [][]string{
	{".........22", "........232", ".......2321", "......2321.", ".....2321..", "..4.2321...", "..44221....", "...441.....", "..1.44.....", ".1.........", "4.........."},
	{"..22...22..", ".2322.2232.", "23322222332", "22113231122", "11.22322.11", "..1223221..", "..1122211..", "..1222221..", "..1444441..", "..1221221..", "..11...11.."},
	{"4.........4", "4.........4", ".4.......4.", "..4.....4..", "...4...4...", "....444....", "...42324...", "..4232224..", "...42214...", "....414....", ".....4....."}}

func cell(x, y, n, i, r int) {
	border := 0x393954
	bg := 0x19192e
	if i >= 0 {
		border = colors[r]
		bg = 0x2a2942
	}
	if selected == n {
		box(x-3, y-3, 56, 56, white)
		bg = 0x47405c
	}
	box(x, y, 50, 50, border)
	box(x+2, y+2, 46, 46, bg)
	if i < 0 {
		return
	}
	sprite(x+8, y+7, 3, icons[i], []int{dark, 0x65678a, colors[r], white, gold})
	if r > 0 {
		box(x+29, y+31, 19, 17, dark)
		label(x+30, y+45, colors[r], f("+%d", r))
	}
	buttons = append(buttons, button{x, y, 50, 50, 10 + n})
}
func inventory() {
	box(0, 200, 800, 2, 0x585175)
	for _, p := range [][2]int{{10, 219}, {237, 308}, {553, 237}} {
		box(p[0], 211, p[1], 259, 0x222239)
		box(p[0]+12, 246, p[1]-24, 1, 0x464361)
	}
	label(24, 235, gold, "RYCERZ")
	label(149, 235, grey, f("Poz. %d", level()))
	box(25, 260, 121, 166, 0x181a32)
	for j := 0; j < 7; j++ {
		box(31+j*6, 304-j*6, 109-j*12, 113+j*6, 0x29284a+j*0x030304)
	}
	box(38, 398, 96, 7, 0x111126)
	sprite(42, 280, 8, []string{"..44444....", "..4..44....", "....22222..", "...2333332.", "...23222222", "...2100100.", "...2222222.", "..4422222..", ".444112211.", "44421255112", "44.2122221.", "4...155551.", "...221..22.", "...11...11.", "..111..1111"}, []int{dark, 0x515180, colors[g.Equipped[1]], white, 0xe53852, gold})
	for i := range gear {
		cell(163, 260+58*i, i, i, g.Equipped[i])
	}
	label(24, 453, white, f("PD  %d / 30", g.XP%30))
	bar(115, 444, 98, g.XP%30, 30, mint)
	count := 0
	for j, v := range g.Pack {
		i := -1
		if v > 0 {
			i = (v - 1) % 3
			count++
		}
		cell(250+j%5*58, 260+j/5*58, j+3, i, (v+2)/3)
	}
	label(250, 235, gold, "PLECAK")
	label(476, 235, grey, f("%d / 15", count))
	btn(250, 433, 282, 33, "Załóż najlepsze", mint)
	i := selected
	r := 0
	worn := i < 3
	if worn {
		r = g.Equipped[i]
		label(567, 235, gold, "NA POSTACI")
	} else {
		v := g.Pack[i-3]
		if v == 0 {
			return
		}
		i = (v - 1) % 3
		r = (v + 2) / 3
		label(567, 235, gold, "W PLECAKU")
	}
	label(567, 273, colors[r], f("%s %s  +%d", gear[i], []string{"rekruta", "lasu", "mgły", "lodu", "żaru", "cieni"}[r], r))
	label(567, 298, grey, f("Kuźnia +%d", g.Forge[i]))
	delta := r - g.Equipped[i]
	if worn {
		delta = 1
	}
	label(567, 324, white, map[bool]string{true: "Po ulepszeniu", false: "Po założeniu"}[worn])
	for j, v := range []int{attack(), health(), stat(2)} {
		y := 347 + j*21
		label(567, y, grey, []string{"Atak", "Życie", "Obrona"}[j])
		label(659, y, white, f("%d", v))
		d := [3][3]int{{3, 0, 0}, {0, 12, 0}, {1, 0, 1}}[i][j] * delta
		if d != 0 {
			c := mint
			if d < 0 {
				c = 0xff8094
			}
			label(703, y, c, f("%+d", d))
		}
	}
	if worn {
		c := gold
		if g.Gold < cost(i) {
			c = grey
		}
		btn(567, 429, 209, 32, f("Ulepsz za %d zł", cost(i)), c)
	} else {
		btn(567, 399, 209, 30, "Załóż", mint)
		btn(567, 433, 209, 31, f("Sprzedaj za %d zł", 3*r), gold)
	}
}
