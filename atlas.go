package main

import (
	"image"
	"image/draw"
	"math"
)

// The atlas works in a half-resolution tile space. The same coordinates guide
// the footpath and the interactive stage markers, including the ferry crossings.
var stops = [...]image.Point{
	{24, 135}, {45, 108}, {28, 78}, {26, 48}, {49, 23},
	{93, 18}, {108, 47}, {87, 72}, {91, 106}, {119, 137},
	{163, 140}, {184, 115}, {157, 87}, {163, 55}, {188, 24},
	{228, 24}, {248, 52}, {224, 79}, {231, 111}, {254, 138},
	{294, 140}, {314, 112}, {292, 86}, {300, 57}, {323, 23},
}

func nodeXY(i int) (int, int) {
	if i >= 25 {
		return starNode(i - 25)
	}
	return 16 + stops[i].X*928/344, 94 + stops[i].Y*434/161
}

var atlasCache *image.RGBA

func atlas() {
	if atlasCache == nil {
		m := &atlasTiles{}
		m.terrain()
		m.details()
		m.scenery()
		m.clouds()
		m.trail()
		atlasCache = image.NewRGBA(image.Rect(0, 0, 928, 434))
		for y := 0; y < 434; y++ {
			for x := 0; x < 928; x++ {
				c := m[y*161/434][x*344/928]
				k := atlasCache.PixOffset(x, y)
				pix := atlasCache.Pix[k : k+4]
				pix[0], pix[1], pix[2], pix[3] = byte(c>>16), byte(c>>8), byte(c), 255
			}
		}
	}
	draw.Draw(img, image.Rect(16, 94, 944, 528), atlasCache, image.Point{}, draw.Src)
}

type atlasTiles [161][344]int

func (m *atlasTiles) fill(x, y, w, h, c int) {
	for j := max(0, y); j < min(161, y+h); j++ {
		for i := max(0, x); i < min(344, x+w); i++ {
			m[j][i] = c
		}
	}
}

func mapNoise(x, y int) int {
	n := uint32(x)*0x9E3779B1 + uint32(y)*0x85ebca77
	n = (n ^ (n >> 15)) * 0x2c1b3c6d
	return int((n ^ (n >> 12)) & 0xffff)
}

// Island outlines are unions of ellipses eroded by a few ripples.
var atlasIsles = [][5]int{
	// region, centre, radii
	{0, 37, 29, 25, 23}, {0, 30, 48, 25, 20}, {0, 44, 55, 18, 19}, {0, 31, 76, 23, 20}, {0, 38, 96, 23, 20}, {0, 42, 110, 24, 17}, {0, 31, 128, 26, 23}, {0, 49, 133, 14, 13},
	{1, 98, 25, 21, 19}, {1, 114, 42, 21, 25}, {1, 94, 58, 18, 21}, {1, 88, 73, 17, 14}, {1, 115, 67, 9, 10}, {1, 95, 111, 24, 17}, {1, 109, 120, 21, 23}, {1, 112, 134, 25, 15}, {1, 92, 137, 16, 12},
	{2, 172, 26, 28, 21}, {2, 162, 43, 23, 24}, {2, 183, 58, 20, 20}, {2, 164, 76, 25, 26}, {2, 176, 92, 17, 21}, {2, 180, 111, 25, 21}, {2, 166, 131, 23, 19}, {2, 187, 129, 20, 15},
	{3, 236, 27, 26, 21}, {3, 250, 42, 21, 25}, {3, 236, 61, 23, 19}, {3, 236, 85, 27, 23}, {3, 251, 91, 19, 24}, {3, 240, 112, 23, 21}, {3, 246, 132, 25, 18}, {3, 224, 132, 11, 11},
	{4, 304, 29, 27, 22}, {4, 319, 38, 20, 27}, {4, 301, 52, 21, 25}, {4, 295, 75, 18, 23}, {4, 313, 84, 20, 22}, {4, 305, 103, 23, 20}, {4, 314, 119, 23, 23}, {4, 302, 132, 23, 19},
}

func (m *atlasTiles) terrain() {
	// rock shadow, rock sun, lip, base, patches, highlights
	shade := [5][6]int{
		{0x583f45, 0xa36b51, 0xe5cc73, 0x7bb849, 0x98cd54, 0xb9db62},
		{0xa5634c, 0xcf9259, 0xffefad, 0xeebb69, 0xffd883, 0xffe6a3},
		{0x32629c, 0x569bcd, 0xe5ffff, 0x84cee6, 0xb6e5f5, 0xe6fcff},
		{0x311f37, 0x6a3645, 0xe27042, 0x804249, 0xa65246, 0xca694c},
		{0x211c39, 0x4a3269, 0xba7cd1, 0x624086, 0x8255a4, 0xa06db8},
	}
	// Signed distance to the nearest shoreline.
	var dist [161][344]float64
	var land [161][344]int
	for y, row := range m {
		for x := range row {
			z := -100.
			a, b := float64(x), float64(y)
			for _, isle := range atlasIsles {
				dx := (a - float64(isle[1])) / float64(isle[3])
				dy := (b - float64(isle[2])) / float64(isle[4])
				d := (1 - math.Sqrt(dx*dx+dy*dy)) * float64(min(isle[3], isle[4]))
				if d > z {
					z = d
					land[y][x] = isle[0]
				}
			}
			z += 1.3*math.Sin(a*.54+b*.16) + 1.55*math.Cos(b*.57-a*.21) + .52*math.Sin(a*1.4+b*1.2) + float64(mapNoise(x, y)%100)/100
			dist[y][x] = z
			// Deep water, shallow water and foam
			n := mapNoise(x/4, y)
			col := 0x153d63
			switch {
			case z > -1:
				col = 0xb3efd9
			case z > -3:
				col = 0x40b8b9
			case z > -5:
				col = 0x2896ad
			case z > -8:
				col = 0x20799a
			case z > -11:
				col = 0x1c5f87
			case z > -16:
				col = 0x1d4e76
			}
			if n%23 == 1 && z <= -1 {
				col += 0x0c1b1b
			}
			if n%61 == 0 && z < -3 {
				col = 0x55bbcc
			}
			m[y][x] = col
		}
	}
	// Draw cliffs with visible lower faces.
	for y, row := range m {
		for x := range row {
			z := dist[y][x]
			if z < 0 {
				continue
			}
			pal := shade[land[y][x]]
			rock := pal[0]
			if mapNoise(x/2, land[y][x])%8 < 3 {
				rock = pal[1]
			}
			m.fill(x, y+1, 1, 5, 0x173d59)
			m.fill(x, y+1, 1, 4, rock)
			a, b := float64(x), float64(y)
			noise := math.Sin(a*.63+b*.22) + math.Cos(b*.9-a*.12) + math.Sin(a*.34-b*.7)
			col := pal[3]
			switch {
			case z < 1.4:
				col = pal[2]
			case z < 3:
				col = pal[3]
			case z+noise*1.4 > 12:
				col = pal[5]
			case z+noise > 6:
				col = pal[4]
			}
			m[y][x] = col
		}
	}
}

func (m *atlasTiles) trail() {
	for i, start := range stops[:24] {
		end := stops[i+1]
		x, y := float64(end.X-start.X), float64(end.Y-start.Y)
		dots := int(math.Round(math.Hypot(x, y) / 5))
		for j := 1; j < dots; j++ {
			t := float64(j) / float64(dots)
			bend := .10 * math.Sin(t*math.Pi)
			if i%2 == 0 {
				bend = -bend
			}
			a, b := start.X+int(math.Round(t*x+y*bend)), start.Y+int(math.Round(t*y-x*bend))
			m.fill(a-2, b-2, 4, 4, 0x49324a)
			m.fill(a-1, b-1, 2, 2, 0xffed96)
		}
	}
}

// Miniatures are anchored at the centre of their feet.
func (m *atlasTiles) stamp(x, y int, p []int, rows ...string) {
	for j, row := range rows {
		for i, glyph := range row {
			if glyph != '.' {
				m.fill(x+i-len(row)/2, y-len(rows)+j, 1, 1, p[glyph-'0'])
			}
		}
	}
}

func (m *atlasTiles) keep(x, y int, night bool) {
	p := []int{0x283349, 0x596078, 0x9ca1b0, 0xf2e5bf, 0x832e49, 0xeb4c42, 0xff8251, 0x694234, 0xffc951}
	if night {
		p = []int{0x18152f, 0x393061, 0x625086, 0x9480c5, 0x39224f, 0x743067, 0xc03370, 0x230f34, 0xff5372}
	}
	m.stamp(x, y, p,
		"..........06655......",
		"..........065554.....",
		"..........0..........",
		".........050.........",
		"........06550........",
		".......0655540.......",
		"......066555440......",
		".....06665554440.....",
		"....0000000000000....",
		"....0033322222100....",
		"...050338222821050...",
		"...060330222021060...",
		"..06550332222206550..",
		".0655540332220655540.",
		".0665540332220665540.",
		"000000000000000000000",
		".03332103322210333210",
		".03882103888210388210",
		".03002103000210300210",
		".03332100777010333210",
		"033322210777012222110",
		"032221110777011111110",
		"000000000000000000000")
}

func (m *atlasTiles) pine(x, y, intensity int) {
	p := [][]int{
		{0x173b40, 0x15604a, 0x318440, 0x77b941, 0x754936},
		{0x19375a, 0x295a76, 0x6bb2c6, 0xf4ffff, 0x42618d},
		{0x251d3e, 0x45235b, 0x7d3588, 0xda64ae, 0x362341},
	}[intensity]
	m.stamp(x, y, p,
		"....0....",
		"...030...",
		"...021...",
		"..03210..",
		"..32110..",
		".0211110.",
		"..03210..",
		".0322110.",
		".3221110.",
		"022111110",
		"011110000",
		"...040...")
}
func (m *atlasTiles) ridge(x, y int, hot bool) {
	p := []int{0x28598e, 0x497eae, 0x77aedc, 0x9cdbef, 0xd7f7ff, 0xffffff}
	if hot {
		p = []int{0x311e39, 0x493047, 0x6c3949, 0x9c4a4b, 0xcd6143, 0xfea557}
	}
	m.stamp(x, y, p,
		".........0.........",
		"........050........",
		".......05540.......",
		".......55430.......",
		"......0554330......",
		".....055544330.....",
		"....05554533320....",
		"....54553343120....",
		"...0544332222110...",
		"..044433322121110..",
		".04433233211121110.",
		".04332232221111110.",
		"0333222222211111110",
		"0222222111111110000")
}
func (m *atlasTiles) palm(x, y int) {
	m.stamp(x, y, []int{0x225051, 0x29855a, 0x73bc4a, 0xb7e34a, 0x753930, 0xbc6c40, 0xffb661},
		"...00...000..",
		"..0320.03210.",
		"...03202100..",
		".00002110000.",
		"0322211422210",
		"0100124500010",
		"...0204410...",
		"...10.4510...",
		".....4654....",
		".....454.....",
		".....464.....",
		"....4654.....",
		"....454......",
		"...4554......")
}
func (m *atlasTiles) scenery() {
	// Northwood forest
	for _, p := range [][2]int{{11, 40}, {17, 35}, {50, 43}, {45, 50}, {54, 52}, {40, 60}, {49, 64}, {18, 68}, {12, 77}, {16, 85}, {43, 85}, {50, 91}, {39, 93}, {20, 99}, {25, 107}, {17, 110}, {61, 112}, {55, 116}, {32, 116}, {11, 127}, {43, 135}, {50, 141}, {39, 145}} {
		m.pine(p[0], p[1], 0)
	}
	m.keep(27, 30, false)
	// Beach towns, sails and palms
	for _, p := range [][2]int{{82, 33}, {90, 43}, {114, 25}, {125, 44}, {122, 61}, {105, 69}, {110, 114}, {122, 124}, {82, 121}, {91, 129}} {
		m.palm(p[0], p[1])
	}
	m.stamp(119, 92, []int{0x242c4b, 0x783c39, 0xc97239, 0xffbc53, 0xfff5bc, 0xc1dbce, 0xe64245},
		".........0666......",
		".........066.......",
		".......4.0.........",
		"......44.04........",
		".....444.044.......",
		"....4444.0444......",
		"...44444.04444.....",
		"...44445.054445....",
		"....5555.055555....",
		".........0.........",
		"0033333333333302200",
		".01222211222222110.",
		"..011111111111110..",
		"...0000000000000...")
	m.stamp(91, 146, []int{0x30314a, 0x99454a, 0xe95644, 0xd19361, 0xffe6af, 0xfff56d},
		".....0.....",
		"....020....",
		"...02210...",
		"..0222110..",
		".000000000.",
		"..0555500..",
		"..0544500..",
		".000000000.",
		"..0444330..",
		"..0222110..",
		"..0222110..",
		"..0444330..",
		"..0444330..",
		".022221110.",
		".022221110.",
		".044443330.",
		".044003330.",
		"00000000000")
	// Glacier ridges
	for _, p := range [][2]int{{157, 31}, {166, 34}, {149, 41}, {182, 65}, {191, 75}, {176, 80}, {192, 92}, {155, 123}, {192, 138}} {
		m.ridge(p[0], p[1], false)
	}
	for _, p := range [][2]int{{173, 32}, {152, 57}, {176, 53}, {187, 49}, {147, 68}, {154, 72}, {181, 95}, {167, 103}, {158, 109}, {182, 142}} {
		m.pine(p[0], p[1], 1)
	}
	// The caldera
	for _, p := range [][2]int{{249, 25}, {257, 36}, {226, 56}, {253, 114}, {222, 132}, {237, 139}} {
		m.ridge(p[0], p[1], true)
	}
	m.stamp(248, 95, []int{0x281831, 0x43223f, 0x642e47, 0x9e4043, 0xeb4436, 0xff7936, 0xffd460, 0x67455c, 0xb47670},
		".............8888877.......",
		"...........88888887777.....",
		"..........88888877777......",
		".........88887777..........",
		"..........87777............",
		"...........887.............",
		"............77.............",
		"...........8.7.............",
		".............4..5..........",
		"..........5.....4..........",
		"...........45554...........",
		".........056666550.........",
		"........04445544440........",
		"........04345234340........",
		".......0423452323410.......",
		"......044335422334110......",
		".....04333454222344110.....",
		"....0423334521223144100....",
		"...044233454212231141100...",
		"..03422344521122211141110..",
		".033323445541112221111110..",
		"032223445441111211111111110",
		"022224455411111111111111110",
		"011144554111111111111111100")
	// Duskwood
	for _, p := range [][2]int{{282, 42}, {290, 48}, {321, 52}, {330, 58}, {317, 61}, {322, 75}, {291, 72}, {285, 105}, {295, 111}, {329, 103}, {323, 130}, {313, 132}, {320, 141}} {
		m.pine(p[0], p[1], 2)
	}
	m.keep(298, 33, true)
}

func (m *atlasTiles) details() {
	for y, line := range m {
		for x, c := range line {
			noise := mapNoise(x, y)
			if noise%39 != 0 {
				continue
			}
			switch c {
			case 0x7bb849, 0x98cd54, 0xb9db62:
				m.fill(x, y, 1, 1, 0x568b3e)
				m.fill(x+1, y-1, 1, 2, 0xd7e566)
				if noise%2 == 0 {
					m.fill(x, y-1, 1, 1, 0xfffcab)
				}
			case 0xffd883, 0xffe6a3:
				m.fill(x, y, 2, 1, 0xe29d60)
			case 0xb6e5f5, 0xe6fcff:
				m.fill(x, y, 2, 1, 0x91c9ef)
			case 0x804249, 0xa65246, 0xca694c:
				m.fill(x, y, 1, 1, 0x793741)
				m.fill(x, y-1, 1, 1, 0xff904d)
			case 0x624086, 0x8255a4, 0xa06db8:
				m.fill(x, y, 1, 2, 0x492966)
				m.fill(x, y-1, 1, 2, 0xf389d1)
			}
		}
	}
	for _, p := range [][2]int{{10, 12}, {64, 31}, {12, 96}, {66, 146}, {130, 87}, {140, 55}, {137, 109}, {183, 152}, {208, 41}, {202, 103}, {269, 71}, {277, 125}, {330, 12}, {333, 144}} {
		m.fill(p[0]-1, p[1], 3, 1, 0x8beeef)
		m.fill(p[0], p[1]-1, 1, 3, 0xeafffc)
	}
	m.flow([]image.Point{{56, 71}, {45, 75}, {44, 69}, {36, 62}, {22, 65}, {16, 62}, {7, 62}}, false)
	m.flow([]image.Point{{232, 9}, {233, 14}, {245, 18}, {244, 27}, {258, 30}, {263, 37}, {273, 37}}, true)
	m.flow([]image.Point{{240, 92}, {236, 97}, {237, 105}, {253, 101}, {258, 98}, {267, 105}, {270, 104}}, true)
	m.flow([]image.Point{{237, 103}, {245, 108}, {247, 118}, {257, 122}, {265, 114}}, true)
	m.flow([]image.Point{{223, 118}, {219, 125}, {227, 133}, {224, 137}, {233, 149}}, true)
	for _, p := range [][2]int{{324, 46}, {312, 92}, {298, 128}} {
		m.stamp(p[0], p[1], []int{0x311a50, 0x6d27a3, 0xca42de, 0xffabe3, 0xfffaff},
			".....0.....",
			"....030....",
			"....0320...",
			".0.04320...",
			".0304320.0.",
			".0323210320",
			".0323213210",
			"..02221110.",
			"..00111100.",
			"00000000000")
	}
}
func (m *atlasTiles) flow(path []image.Point, hot bool) {
	palette := []int{0x50724c, 0x44bed2, 0x9fe8cf}
	if hot {
		palette = []int{0x792744, 0xff532e, 0xffc345}
	}
	for i, c := range palette {
		for j, p := range path[:len(path)-1] {
			v := path[j+1].Sub(p)
			n := max(v.X, -v.X, v.Y, -v.Y)
			for k := 0; k < n; k++ {
				r := 2 - i
				m.fill(p.X+v.X*k/n-r, p.Y+v.Y*k/n-r, 2*r+1, 2*r+1, c)
			}
		}
	}
}
func (m *atlasTiles) clouds() {
	for _, p := range []image.Point{{4, 10}, {63, 158}, {132, 7}, {208, 156}, {272, 12}, {344, 115}} {
		m.stamp(p.X, p.Y, []int{0x7094bf, 0xadcbe0, 0xe7f4fb, 0xfffefa},
			"........33333..........",
			"......33333222.........",
			".....3333333221........",
			"...333333322221222.....",
			"...3333322222112211....",
			".33332212221112211111..",
			"33222211111111111111110",
			".111111111000000000....",
			"....000000.............")
	}
}
