package main

import (
	"math"
	"math/rand"
)

// Each band wraps seamlessly at 480 art pixels. Only the visible stage is
// cached, so a long walk does not allocate increasingly large textures.
const horizonWidth = 480

type scenery [78][horizonWidth]int
type vista struct {
	sky, clouds, ridge, shore, road, canvas scenery
	stage                                   int
}

var panorama *vista

type biomeColors struct {
	zenith, horizon, glow, sun, vapor, cloud, mist     int
	high, peak, shade, mid, middleLight, water, ripple int
	deep, pine, leaf, edge, rim, soil, stone           int
}

var biomes = [...]biomeColors{
	// Forest in copper sunlight.
	{0x966499, 0xffc883, 0xffdf8d, 0xfffbc3, 0xe68c8e, 0xffc495, 0xffde9d,
		0xd9807a, 0xffb180, 0xbb6d7f, 0x765276, 0xac6c72, 0xcc7570, 0xffbe80,
		0x182833, 0x214942, 0x507840, 0x9dae43, 0xf5d457, 0x302233, 0x69403e},
	// The archipelago.
	{0x3679c2, 0x92efe1, 0xffeba9, 0xfffbdb, 0x8bcbd9, 0xffece1, 0xfffcf0,
		0x71a1b6, 0xb8e0cb, 0x5990ac, 0x386183, 0x4ea795, 0x216d96, 0x64dada,
		0x18283e, 0x195060, 0x278970, 0x68c581, 0xffec94, 0x262137, 0x61424a},
	// The glacier.
	{0x232e73, 0xadb4fe, 0x4cdac9, 0xdcfcff, 0x727dc3, 0xa7c5f9, 0xb8f8ff,
		0x6178b1, 0xd1f2ff, 0x495499, 0x3e417b, 0x6da2d7, 0x687bc7, 0x79dafb,
		0x191e49, 0x273b71, 0x4561a2, 0x7cc8e7, 0xe1ffff, 0x211d3e, 0x444774},
	// The burnt valley.
	{0x4b264d, 0xff8047, 0xff9a41, 0xffde6a, 0x853454, 0xc84a48, 0xff8343,
		0xa53c49, 0xff813f, 0x872b45, 0x502039, 0xad3741, 0xca3433, 0xffb642,
		0x1e132c, 0x3b1a34, 0x822b3c, 0xd6462d, 0xffb63e, 0x201327, 0x53263b},
	// The amethyst citadel.
	{0x201e53, 0xc569b0, 0x927cfc, 0xffdfff, 0x5e4496, 0xb16aca, 0xeb89d0,
		0x754792, 0xee8fd0, 0x552f7b, 0x3f2664, 0x8357a4, 0x703887, 0xfa82cd,
		0x191935, 0x30234e, 0x5f3b84, 0x9d58ce, 0xffb4d7, 0x1a152e, 0x3c2d55},
}

func haze(a, b, n, scale int) int {
	n = max(0, min(scale, n))
	v := 0
	for shift := 0; shift <= 16; shift += 8 {
		v |= (((a>>shift&255)*(scale-n) + (b>>shift&255)*n) / scale) << shift
	}
	return v
}
func (s *scenery) paint(x, y, w, h, c int) {
	if x < 0 || x >= horizonWidth {
		x = (x%horizonWidth + horizonWidth) % horizonWidth
	}
	for j := max(0, y); j < min(y+h, 78); j++ {
		for i := x; i < min(x+w, horizonWidth); i++ {
			s[j][i] = c
		}
		for i := 0; i < x+w-horizonWidth; i++ {
			s[j][i] = c
		}
	}
}
func (s *scenery) oval(x, y, w, h, c int) {
	for i := -h; i <= h; i++ {
		a := int(float64(w)*math.Sqrt(1-float64(i*i)/float64(h*h)) + .45)
		s.paint(x-a, y+i, 2*a+1, 1, c)
	}
}

// Local weather shifts the entire aerial perspective of a stage, keeping
// the saturated near ground distinct from the distant ridges.
func stageLight(stage int) biomeColors {
	p := biomes[stage/5]
	var hue int
	var fraction int
	switch stage {
	case 1:
		hue, fraction = 0xdda6c5, 28
	case 2:
		hue, fraction = 0x7bc7ad, 48
	case 3:
		hue, fraction = 0x443782, 49
	case 6:
		hue, fraction = 0xe6c6d6, 40
	case 7:
		hue, fraction = 0x39e8d8, 25
	case 8:
		hue, fraction = 0x252955, 65
	case 11:
		hue, fraction = 0x55d6ef, 37
	case 12:
		hue, fraction = 0xf9859b, 38
	case 13:
		hue, fraction = 0x321e83, 45
	case 15:
		hue, fraction = 0x653a4a, 47
	case 16:
		hue, fraction = 0xff4c20, 23
	case 17:
		hue, fraction = 0x45183b, 38
	case 18:
		hue, fraction = 0xfc5b46, 19
	case 21:
		hue, fraction = 0x252563, 49
	case 22:
		hue, fraction = 0x3e84bb, 46
	case 23:
		hue, fraction = 0xe44489, 32
	case 4, 9, 14, 19, 24:
		hue, fraction = 0x250e49, 46
	}
	for _, c := range []*int{&p.zenith, &p.horizon, &p.cloud, &p.vapor, &p.high, &p.shade, &p.mist} {
		*c = haze(*c, hue, fraction, 100)
	}
	for _, c := range []*int{&p.mid, &p.middleLight, &p.peak, &p.pine, &p.leaf} {
		*c = haze(*c, hue, fraction, 210)
	}
	return p
}

func (b *vista) daylight(r *rand.Rand, p biomeColors, sun int) {
	s := &b.sky
	world, local := b.stage/5, b.stage%5
	c := []int{p.zenith, haze(p.zenith, 0x552762, 1, 3), haze(p.zenith, 0x138eb9, 1, 3), haze(p.zenith, 0x452454, 2, 3), 0x241439}[local]
	ySun := []int{22, 26, 17, 25, 18}[local]
	for y := 0; y < 78; y++ {
		col := haze(c, p.horizon, y, 43)
		for x := 0; x < horizonWidth; x++ {
			dx, dy := x-sun, y-ySun
			d := int(math.Sqrt(float64(dx*dx + dy*dy)))
			s[y][x] = haze(col, p.glow, (64-d)/5, 17)
		}
	}
	if world == 2 {
		// Shafts of the northern lights.
		for x := 0; x < horizonWidth; x++ {
			crest := int(math.Sin(float64(x)/58)*9 + math.Sin(float64(x)/15)*3 + 14)
			for y := 0; y < crest; y++ {
				s[y][x] = haze(s[y][x], 0x57ffc8, y*(r.Intn(4)+8), crest*(15-local))
			}
		}
	}
	if world >= 2 || local > 2 {
		for i := 0; i < 105; i++ {
			x, y := r.Intn(horizonWidth), r.Intn(28)
			if i%15 == 0 {
				s.paint(x-1, y, 3, 1, p.cloud)
				s.paint(x, y-1, 1, 3, p.cloud)
			}
			s.paint(x, y, 1, 1, p.sun)
		}
	}
	radius := 10
	if local == 4 {
		radius = 15
	}
	s.oval(sun, ySun, radius+2, radius+2, haze(p.glow, p.sun, 1, 3))
	s.oval(sun, ySun, radius, radius, p.sun)
	if b.stage == 8 || b.stage == 21 {
		s.oval(sun-4, ySun-4, radius, radius, haze(p.zenith, p.horizon, 1, 3))
	}
	if local == 4 {
		s.oval(sun, ySun, radius-1, radius-1, 0x312046)
	}
	for i := 0; i < 13; i++ {
		x, y := r.Intn(42)+i*38, r.Intn(27)+3
		w := r.Intn(18) + 9
		if i%4 == 0 {
			y = 34
			w += 26
		}
		s := &b.clouds
		for j := 0; j < 7; j++ {
			a, b := r.Intn(w), r.Intn(4)+2
			s.oval(x+a, y-b/2, b*2, b, haze(p.vapor, p.cloud, j, 11))
		}
		s.paint(x-14, y+3, w+19, 1, p.cloud)
		s.paint(x-3, y+1, w+11, 1, p.cloud)
		s.paint(x-7, y+5, w, 1, p.mist)
	}
}

// Individually stepped snow slopes, island bluffs, and volcanic rock.
func (s *scenery) cliff(r *rand.Rand, x, y, w, base, world int, p biomeColors) {
	for i := -w; i <= w; i++ {
		f := math.Abs(float64(i)) / float64(w)
		if world == 1 {
			f = f * f * f
		}
		yy := y + int(f*float64(base-y)) + r.Intn(3)
		if world == 3 && f < .17 {
			yy = y + 3
		}
		if yy >= base {
			continue
		}
		col := p.high
		if i < 0 {
			col = p.shade
		}
		s.paint(x+i, yy, 1, base-yy, col)
		if world == 1 {
			if (i+w)%5 < 2 {
				s.paint(x+i, yy, 1, base-yy, p.shade)
			}
			s.paint(x+i, yy, 1, 3, p.peak)
		} else if world == 2 {
			snow := (base-yy)/3 + r.Intn(4) + int(1+math.Sin(float64(i)/3)*3)
			c := p.peak
			if i < 0 {
				c = haze(p.peak, p.high, 1, 2)
			}
			s.paint(x+i, yy, 1, snow, c)
		} else if i >= 0 && f < .8 {
			s.paint(x+i, yy, 1, r.Intn(3)+1, p.peak)
		}
	}
	if world == 3 {
		for j := 0; j < 3; j++ {
			dx := 0
			for i := 3; i < base-y; i++ {
				if r.Intn(3) > 0 {
					dx += r.Intn(3) - j
				}
				s.paint(x+dx, y+i, 2, 1, p.peak)
			}
		}
		s.paint(x-w/6, y+2, w/3, 2, p.glow)
	}
}

func (s *scenery) spire(x, base, h, w, c, light, window int) {
	y := base - h
	s.paint(x-w, y, w*2+1, h, c)
	s.paint(x-w, y, 1, h, light)
	s.paint(x-w-1, y, w*2+3, 2, c)
	s.paint(x-w-1, y+2, w*2+3, 1, light)
	for j := 0; j < 2*w+2; j++ {
		d := w + 1 - j/2
		s.paint(x-d, y-j, d*2+1, 1, c)
		s.paint(x-d, y-j, 1, 1, light)
	}
	s.paint(x, y-w*2-6, 1, 6, c)
	for j := y + 5; j < base-3; j += 6 {
		for i := x - w + 2; i < x+w; i += 3 {
			s.paint(i, j, 1, 3, window)
		}
	}
}
func (s *scenery) fortress(x, y int, p biomeColors) {
	for i := -2; i <= 2; i++ {
		h := []int{13, 22, 32, 17, 12}[i+2]
		s.spire(x+i*7, y, h, 4, p.mid, p.middleLight, p.sun)
	}
	s.paint(x-20, y-9, 41, 9, p.mid)
	for i := -20; i <= 20; i += 4 {
		s.paint(x+i, y-11, 2, 3, p.mid)
	}
	s.oval(x, y-3, 3, 4, p.shade)
	s.paint(x-3, y-3, 7, 3, p.shade)
	s.paint(x+1, y-46, 8, 2, p.rim)
	s.paint(x+4, y-44, 7, 1, p.edge)
}

func (s *scenery) pineTree(x, y, h, world int, p biomeColors) {
	s.paint(x, y-h, 1, h, p.pine)
	for j := 2; j < h-1; j++ {
		w := (j/3 + j%4) / 2
		if world == 3 || world == 4 {
			if j%5 == 1 {
				s.paint(x-w, y-h+j, w, 1, p.deep)
				s.paint(x-w, y-h+j-3, 1, 3, p.deep)
			}
			continue
		}
		s.paint(x-w, y-h+j, w*2+1, 1, p.pine)
		if j%4 != 3 {
			s.paint(x, y-h+j, w+1, 1, p.leaf)
		}
		if world == 2 && j%4 == 2 {
			s.paint(x-w, y-h+j, w*2+1, 1, p.edge)
		}
	}
}
func (s *scenery) palm(x, y, h int, p biomeColors) {
	for i := 0; i < h; i++ {
		dx := i * i / 120
		s.paint(x+dx, y-i, 2, 1, p.deep)
		s.paint(x+dx+2, y-i, 1, 1, p.leaf)
	}
	x += h * h / 120
	y -= h
	for _, side := range []int{-1, 1} {
		for k := 0; k < 3; k++ {
			for i := 0; i < 14-k*3; i++ {
				top := y - i*(k+1)/2 + i*i/13
				s.paint(x+i*side, top, 1, 4+i%3, p.pine)
				s.paint(x+i*side, top, 1, 2, p.leaf)
				if i < 8 {
					s.paint(x+i*side, top, 1, 1, p.edge)
				}
			}
		}
	}
}
func (s *scenery) sail(x, y int, p biomeColors) {
	s.paint(x, y-21, 1, 20, p.mid)
	s.paint(x+1, y-21, 6, 2, p.edge)
	for j := 0; j < 13; j++ {
		s.paint(x-j+1, y-17+j, j, 1, p.mist)
		s.paint(x+2, y-14+j, j*2/3, 1, p.cloud)
	}
	s.paint(x-11, y-3, 22, 2, p.mid)
	s.paint(x-8, y-1, 15, 2, p.shade)
}
func (b *vista) relief(r *rand.Rand, p biomeColors) {
	world, local := b.stage/5, b.stage%5
	s := &b.ridge
	for i := 0; i < 9; i++ {
		x := i*57 + r.Intn(23)
		top := r.Intn(15) + 21
		if world == 2 {
			top -= 12
		}
		s.cliff(r, x, top, r.Intn(27)+32, 55, world, p)
	}
	if world == 4 {
		for i := 0; i < 34; i++ {
			x := r.Intn(16) + i*14
			s.spire(x, 55, r.Intn(20)+8, 3+r.Intn(3), p.shade, p.high, p.mist)
		}
	}
	for x := 0; x < horizonWidth; x++ {
		yy := 46 + int(4*math.Sin(float64(x)*math.Pi/60)) + r.Intn(2)
		if world == 0 || world == 2 {
			h := r.Intn(9)
			for j := 0; j < h; j++ {
				s.paint(x-j/4, yy-h+j, 1+j/4*2, 1, p.mid)
			}
		}
		s.paint(x, yy, 1, 55-yy, p.mid)
		s.paint(x, yy, 1, 1, p.middleLight)
	}
	if b.stage == 18 {
		s.cliff(r, 337, 3, 68, 55, world, p)
	}
	if b.stage == 11 {
		// A frozen cascade flowing from a notch in the ridge.
		for _, x := range []int{88, 311} {
			s.paint(x-5, 33, 23, 21, p.shade)
			s.paint(x-6, 32, 25, 2, p.peak)
			for j := 0; j < 13; j++ {
				s.paint(x+j, 33, 1, 21, haze(p.peak, p.edge, r.Intn(4), 4))
				s.paint(x+j, 33, 1, r.Intn(7), p.sun)
			}
			for j := 0; j < 5; j++ {
				s.oval(x+j*4, 54, 4, r.Intn(3)+1, p.peak)
			}
		}
	}
	if b.stage == 22 {
		// The ghost bridge, stretching between two embankments.
		for x := 0; x < 480; x++ {
			h := int(10 * math.Sqrt(1-math.Pow(float64(x%40-20)/20, 2)))
			s.paint(x, 38, 1, 16-h, p.mid)
		}
		s.paint(0, 37, 480, 1, p.middleLight)
		for x := 0; x < 480; x += 40 {
			s.paint(x, 32, 2, 6, p.mid)
			s.paint(x, 31, 2, 2, p.sun)
		}
	}
	if local == 4 || b.stage == 6 || b.stage == 16 || b.stage == 23 {
		s.fortress(86, 45, p)
	}
	waterline := 54
	if world == 1 || b.stage == 1 || b.stage == 17 {
		waterline = 48
	}
	for j := waterline; j < 68; j++ {
		s.paint(0, j, 480, 1, haze(p.water, p.mid, j-54, 18))
		for i := 0; i < 17; i++ {
			s.paint(r.Intn(480), j, 1+r.Intn(12), 1, haze(p.ripple, p.water, r.Intn(3), 4))
		}
	}
	if world == 1 {
		s.sail(120, 58, p)
		s.sail(392, 56, p)
	}
}
func (b *vista) verge(r *rand.Rand, p biomeColors) {
	w := b.stage / 5
	s := &b.shore
	for i := 0; i < 6; i++ {
		x := i*80 + r.Intn(35)
		s.oval(x, 69, 32, 8, p.pine)
		if b.stage == 2 {
			h := r.Intn(12) + 17
			s.paint(x, 65-h, 6, h, p.deep)
			s.paint(x+4, 65-h, 2, h, p.pine)
			for j := 0; j < 8; j++ {
				a, b := x-12+r.Intn(27), 60-h+r.Intn(15)
				s.oval(a, b, 10, 7, p.pine)
				s.oval(a+2, b-2, 9, 6, p.leaf)
				s.oval(a+4, b-6, 4, 2, p.edge)
			}
		} else if b.stage == 21 {
			for i := 0; i < 4; i++ {
				a, b := x-16+r.Intn(32), 49+r.Intn(9)
				s.paint(a, b, 3, 65-b, p.deep)
				s.paint(a-3, b+3, 9, 3, p.deep)
				s.paint(a-3, b+3, 9, 1, p.leaf)
			}
		} else if b.stage == 16 {
			s.spire(x, 64, 16, 6, p.pine, p.leaf, p.glow)
		} else if w == 1 {
			if i%2 == 0 {
				continue
			}
			s.palm(x, 63, r.Intn(15)+18, p)
		} else if w == 4 {
			s.paint(x, 43, 6, 24, p.pine)
			s.paint(x+1, 43, 1, 24, p.leaf)
			s.paint(x-2, 41, 10, 3, p.deep)
			s.paint(x-1, 39, 8, 2, p.edge)
		} else {
			for j := 0; j < 4; j++ {
				s.pineTree(x-20+r.Intn(40), 65, r.Intn(22)+6, w, p)
			}
		}
	}
	for i := 0; i < 125; i++ {
		x := r.Intn(480)
		y := r.Intn(6) + 63
		s.oval(x, y, 6, 3, p.leaf)
		s.oval(x-2, y+2, 6, 4, p.pine)
		s.oval(x-3, y+4, 7, 3, p.deep)
		for j := 0; j < 5; j++ {
			s.paint(x+r.Intn(8)-5, y-3+r.Intn(4), 2, 1, p.edge)
		}
	}
	s = &b.road
	s.paint(0, 68, 480, 10, p.soil)
	for x := 0; x < 480; {
		size := r.Intn(13) + 7
		s.paint(x, 69, size-1, 5, p.stone)
		s.paint(x+1, 74, size-3, 1, p.stone)
		s.paint(x+1, 70, size-2, 1, p.leaf)
		s.paint(x+1, 72, r.Intn(3)+1, 1, p.soil)
		s.paint(x-2, 76, size-4, 2, p.stone)
		x += size
	}
	s.paint(0, 68, 480, 1, p.rim)
	s.paint(0, 69, 480, 1, p.edge)
	for i := 0; i < 120; i++ {
		x := r.Intn(480)
		s.paint(x, 70, r.Intn(3)+1, r.Intn(3)+1, p.edge)
		if w < 2 {
			h := r.Intn(4) + 1
			s.paint(x, 68-h, 1, h, p.edge)
			s.paint(x-1, 69-h, 1, h-1, p.rim)
			if i%7 == 0 {
				s.paint(x, 67-h, 2, 2, p.sun)
				s.paint(x+1, 67-h, 1, 1, 0xf67849)
			}
		}
	}
}

// The canopy and foreground ruins frame the play area and never cross the duel.
func frameVista(s *scenery, p biomeColors, stage int) {
	w := stage / 5
	for _, sign := range []int{-1, 1} {
		at := func(x, y, width, height, c int) {
			if sign < 0 {
				x = 480 - x - width
			}
			s.paint(x, y, width, height, c)
		}
		if stage%5 == 4 {
			for _, x := range []int{9, 27} {
				at(x, 12, 10, 56, p.deep)
				at(x+7, 13, 2, 55, p.leaf)
				for i := 0; i < 7; i++ {
					at(x, 12+i*8, 10, 1, p.pine)
				}
				at(x-4, 7, 18, 6, p.deep)
				at(x-3, 9, 16, 2, p.edge)
				at(x-4, 65, 18, 3, p.deep)
				at(x-2, 62, 14, 3, p.pine)
			}
			for i := 0; i < 13; i++ {
				at(0, i, 65-i*3, 1, p.deep)
			}
			at(45, 0, 1, 31, p.deep)
			at(43, 27, 5, 8, p.deep)
			at(44, 29, 3, 4, p.rim)
			at(45, 30, 1, 2, p.sun)
		} else if w == 0 {
			for y := 0; y < 68; y++ {
				d := max(0, 17-y)
				at(0, y, 15+d*2, 1, p.deep)
				at(14+d*2, y, 2, 1, p.pine)
				if y > 47 {
					at(0, y, 17+(y-47)/3, 1, p.deep)
				}
			}
			for i := 0; i < 18; i++ {
				x, y := i*4, (i*15+stage)%11-i/2
				if sign < 0 {
					x = 479 - x
				}
				s.oval(x, y, 10, 7, p.leaf)
				s.oval(x-3, y-2, 10, 7, p.pine)
				s.oval(x-5, y-6, 11, 8, p.deep)
			}
			for j := 0; j < 3; j++ {
				x := 26 + j*12
				h := 16 + (stage+3*j)%7
				at(x, 5, 1, h, p.pine)
				for k := 0; k < 4; k++ {
					at(x-1+k%2, 7+4*k, 2, 3, p.leaf)
				}
			}
		} else if stage == 5 {
			for i := 0; i < 36; i++ {
				d := i
				if sign < 0 {
					d += 6
				}
				y := 25 + d*d/55 + (d%11)/3
				c := []int{p.cloud, p.high, p.mist, p.mist, p.peak}[i/3%5]
				at(i, y, 1, 68-y, c)
				at(i, y, 1, 4+i%3, p.leaf)
				at(i, y, 1, 2, p.edge)
				at(i, 54+d%4, 1, 14, haze(c, p.mid, 1, 3))
				at(i, 59+d%4, 1, 9, p.pine)
			}
		} else if stage == 16 {
			for _, x := range []int{8, 31} {
				for i := 0; i < 10-x/8; i++ {
					at(x, i*6, 5, 7, p.deep)
					at(x+2, i*6+2, 1, 3, p.glow)
					at(x+1, i*6+4, 3, 5, p.deep)
				}
			}
		} else if w == 4 {
			for i := 0; i < 4; i++ {
				at(0, i*5, 45-10*i, 5, p.deep)
			}
			at(4, 17, 9, 51, p.deep)
			at(13, 17, 2, 51, p.leaf)
			at(23, 9, 1, 23, p.deep)
			at(21, 27, 5, 7, p.pine)
			at(22, 28, 3, 5, p.rim)
		} else if w == 2 || w == 3 {
			for i := 0; i < 4; i++ {
				x := i * 9
				for j := 0; j < 36-i*7; j++ {
					d := j / 6
					at(x+d, 67-j, 7, 1, p.pine)
					at(x+d+4, 67-j, 3, 1, p.leaf)
					at(x+d+6, 67-j, 1, 1, p.edge)
				}
			}
		}
	}
}
func (s *scenery) scroll(src *scenery, offset int) {
	offset %= 480
	for y, row := range src {
		for x, c := range row {
			if c != 0 {
				s[y][(x+480-offset)%480] = c
			}
		}
	}
}
func landscape(stage, distance, frame int) {
	if stage >= 25 {
		stellarScene(stage, distance, frame)
		return
	}
	w := stage / 5
	p := stageLight(stage)
	sun := []int{338, 137, 311, 130, 332}[stage%5]
	if panorama == nil || panorama.stage != stage {
		panorama = &vista{stage: stage}
		r := rand.New(rand.NewSource(int64(stage + 163)))
		panorama.daylight(r, p, sun)
		panorama.relief(r, p)
		panorama.verge(r, p)
	}
	canvas := &panorama.canvas
	*canvas = panorama.sky
	canvas.scroll(&panorama.clouds, distance/44+frame/12)
	canvas.scroll(&panorama.ridge, distance/26)
	for i := 0; i < 18; i++ {
		x := sun + (i*859+frame/5)%42 - 21
		canvas.paint(x, 54+i%7, 3+i%6, 1, p.mist)
	}
	canvas.scroll(&panorama.shore, distance/5)
	frameVista(canvas, p, stage)
	canvas.scroll(&panorama.road, distance/2)
	for j := 0; j < 28; j++ {
		x := (701*j + frame/4 - distance/3) % 480
		y := (483*j + frame/3) % 68
		if w >= 3 {
			y = 67 - y
		}
		if stage == 8 {
			for i := 0; i < 3; i++ {
				canvas.paint(x-i, (y+frame)%68+i*2, 1, 2, p.cloud)
			}
			continue
		}
		canvas.paint(x, y, 1, 1, p.sun)
		if j%5 == 0 {
			canvas.paint(x-1, y+1, 2, 1, p.rim)
		}
	}
	for y, row := range canvas {
		for i := 0; i < 480; {
			j := i + 1
			for j < 480 && row[j] == row[i] {
				j++
			}
			box(i*2, 44+y*2, (j-i)*2, 2, row[i])
			i = j
		}
	}
}
