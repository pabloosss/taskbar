package main

import "fmt"

var gear = [slots]string{"Miecz", "Pancerz", "Amulet", "Hełm", "Tarcza", "Buty", "Pierścień", "Rękawice"}
var suffix = [maxRank + 1]string{"rekruta", "dziczy", "dębu", "gaju", "rafy", "sztormu", "głębin", "śniegu", "lodu", "zorzy", "iskier", "magmy", "ognia", "mgły", "nocy", "cieni", "run", "feniksa", "smoka", "chmur", "nieba", "eteru", "słońca", "bogów", "wieczności", "gwiazd", "pulsara", "kosmosu"}
var quality = [...]string{"Stal", "Szmaragd", "Szafir", "Ametyst", "Rubin", "Złoto", "Mityczny", "Niebiański", "Boski", "Kosmiczny"}

// Ground loot has positive rank. Rank 0 is standard issue and takes no space.
func item(slot, rank int) int { return rank*slots + slot }
func kind(code int) int       { return code % slots }
func rank(code int) int       { return code / slots }
func tier(r int) int          { return (r + 2) / 3 }
func title(code int) string   { return gear[kind(code)] + " " + suffix[rank(code)] }
func worth(code int) int      { return rank(code) * 5 }

type attributes struct{ Atk, HP, Def, Crit, Haste int }

func withGear(eq, forge [slots]int) attributes {
	for i := range eq {
		eq[i] += forge[i]
	}
	return attributes{
		Atk:   4*g.Legacy[0] + 8 + 2*g.Talents[0] + 2*level() + 3*eq[0] + eq[2] + eq[6] + 2*eq[7],
		Haste: 100 + eq[5] + 4*g.Talents[9] + 3*g.Talents[13],
		HP:    30*g.Talents[11] + 30*g.Legacy[1] + 88 + 20*g.Talents[3] + 12*level() + 14*eq[1] + 7*eq[3] + 5*eq[5],
		Def:   3*g.Talents[12] + 2*g.Legacy[2] + 2*g.Talents[4] + eq[4] + eq[2]/2 + eq[3]/2,
		Crit:  min(80, 10+3*g.Talents[1]+eq[6]+eq[7]),
	}
}
func stats() attributes { return withGear(g.Equipped, g.Forge) }
func attack() int       { return stats().Atk }
func health() int       { return stats().HP }
func adjustHP(old int) {
	if g.HP > 0 {
		g.HP = min(health(), g.HP+max(0, health()-old))
	}
}
func locate(a []int, v int) int {
	for j, x := range a {
		if x == v {
			return j
		}
	}
	return -1
}
func owned(v int) bool {
	return g.Equipped[kind(v)] == rank(v) || locate(g.Pack[:], v) >= 0 || locate(g.Stash[:], v) >= 0
}
func rewardItem(code int) {
	g.LastDrop = code
	if owned(code) {
		g.Gold += worth(code)
		g.Log = fmt.Sprintf("Duplikat  +%d zł", worth(code))
		return
	}
	bag := g.Pack[:]
	j := locate(bag, 0)
	inVault := false
	if j < 0 {
		bag = g.Stash[:]
		j = locate(bag, 0)
		inVault = true
	}
	if j < 0 {
		g.Gold += worth(code)
		g.Log = "Sprzedano łup"
		return
	}
	bag[j] = code
	g.Log = fmt.Sprintf("%s +%d", title(code), rank(code))
	if inVault {
		g.Log = "W skrytce: " + gear[kind(code)]
	}
	if g.Auto && rank(code) > g.Equipped[kind(code)] {
		wear(bag, j)
		g.Log = "Założono: " + gear[kind(code)]
	}
}
func wear(a []int, j int) {
	if j < 0 || j >= len(a) || a[j] == 0 {
		return
	}
	oldHP := health()
	i := kind(a[j])
	old := g.Equipped[i]
	g.Equipped[i] = rank(a[j])
	a[j] = 0
	if old > 0 {
		a[j] = item(i, old)
	}
	adjustHP(oldHP)
}
func equipBest() {
	for j, v := range g.Pack {
		if rank(v) > g.Equipped[kind(v)] {
			wear(g.Pack[:], j)
		}
	}
}
func transfer(from, to []int, j int) int {
	if j < 0 || j >= len(from) || from[j] == 0 {
		return -1
	}
	dst := locate(to, 0)
	if dst < 0 {
		return -1
	}
	to[dst], from[j] = from[j], 0
	return dst
}
func sell(j int) {
	if j < 0 || j >= len(g.Pack) {
		return
	}
	g.Gold += worth(g.Pack[j])
	g.Pack[j] = 0
}
func cost(i int) int { return 25 * (1 + g.Forge[i]) }
func upgrade(i int) bool {
	if i < 0 || i >= slots || g.Forge[i] >= forgeCap || g.Gold < cost(i) {
		return false
	}
	old := health()
	g.Gold -= cost(i)
	g.Forge[i]++
	adjustHP(old)
	return true
}
