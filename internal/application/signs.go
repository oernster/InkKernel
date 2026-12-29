package application

import (
	"math"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/geography"

	"inkkernel/internal/domain/crops"
)

// The signs are small drawings that stand for a subject or a tool. They carry no figure of their own.

func signShare(r leaves.Room) []leaves.Mark {
	y, deep := r.H*.3, r.H*.4
	return []leaves.Mark{leaves.Box(0, y, r.W*.4, deep, yellow, inner), leaves.Box(r.W*.4, y, r.W*.57, deep, shellF, inner), leaves.Box(r.W*.97, y, r.W*.03, deep, white, fine)}
}

func signBasket(r leaves.Room) (out []leaves.Mark) {
	const nuts, across, kernels = 10, 5, 2
	size := min(r.W/11, r.H/5)
	for i := range nuts {
		fill := shellF
		if i%across < kernels {
			fill = yellow
		}
		out = append(out, leaves.Disc{X: r.W*.12 + float64(i%across)*r.W*.19, Y: r.H * (.3 + .42*float64(i/across)), R: size, Fill: fill, Edge: fine})
	}
	return out
}

func signLever(r leaves.Room) []leaves.Mark {
	const hinge, side = 14, 20
	middle := r.H * .5
	out := []leaves.Mark{leaves.Disc{X: r.W * .3, Y: middle, R: r.H * .15, Fill: leaves.Fill{Hue: leaves.Orange, Pattern: "up"}, Edge: inner}}
	for _, d := range []float64{-1, 1} {
		out = append(out, leaves.Poly{At: [][2]float64{{side, middle}, {r.W * .3, middle + d*r.H*.17}, {r.W - side, middle + d*r.H*.4}}, Edge: 13})
	}
	return append(out, leaves.Disc{X: side, Y: middle, R: hinge, Fill: white, Edge: 6})
}

func signPoint(r leaves.Room) (out []leaves.Mark) {
	for _, s := range [][2]float64{{.27, .15}, {.73, .015}} {
		x, wide := r.W*s[0], r.W*s[1]
		out = append(out, arrow([][2]float64{{x, 6}, {x, r.H * .42}}, "", 10)...)
		out = append(out, filled([][2]float64{{x - r.W*.14, r.H * .46}, {x + r.W*.14, r.H * .46}, {x + wide, r.H * .7}, {x - wide, r.H * .7}, {x - r.W*.14, r.H * .46}}, red, inner))
	}
	return append(out, leaves.Box(0, r.H*.7, r.W, r.H*.2, shellF, inner))
}

func signDrying(r leaves.Room) (out []leaves.Mark) {
	for i, water := range []float64{.24, .04} {
		x, tall := r.W*(.12+.46*float64(i)), r.H*.95
		out = append(out, leaves.Box(x, r.H-tall*.75, r.W*.3, tall*.75, yellow, inner), leaves.Box(x, r.H-tall*(.75+water), r.W*.3, tall*water, cyan, inner))
	}
	return out
}

func signBatch(r leaves.Room) []leaves.Mark {
	size := min(r.W/19, r.H/8)
	out := []leaves.Mark{leaves.Line(r.W*.44, 0, r.W*.44, r.H, fine, leaves.Black)}
	for k, b := range []struct{ many, across int }{{4, 2}, {6, 3}} {
		for i := range b.many {
			out = append(out, leaves.Disc{X: r.W*(.13+.5*float64(k)) + float64(i%b.across)*size*2.5, Y: r.H*.3 + float64(i/b.across)*size*2.6, R: size, Fill: yellow, Edge: fine})
		}
	}
	return out
}

func signWarm(r leaves.Room) []leaves.Mark {
	const ticks = 5
	x, size := r.W/2, r.H*.13
	out := []leaves.Mark{leaves.Box(x-size*.5, 4, size, r.H-2*size, white, 6), leaves.Box(x-size*.3, r.H*.35, size*.6, r.H*.5, red, 0), leaves.Disc{X: x, Y: r.H - size - 2, R: size, Fill: red, Edge: 6}}
	for i := range ticks {
		y := r.H * (.1 + .13*float64(i))
		out = append(out, leaves.Line(x+size*.5, y, x+size*1.1, y, inner, leaves.Black))
	}
	return out
}

func signField(r leaves.Room) (out []leaves.Mark) {
	const squares, across, down, gap = 13, 5, 3, 6
	size := min(r.W/across, r.H/down)
	for i := range squares {
		wide := size
		if i == squares-1 {
			wide /= 2
		}
		out = append(out, leaves.Box((r.W-across*size)/2+size*float64(i%across), size*float64(i/across), wide-gap, size-gap, green, fine))
	}
	return out
}

// signCurve are the pecans of the study on drying: how many halves came out whole.
func (b *Book) signCurve(r leaves.Room) []leaves.Mark {
	var line [][2]float64
	last := 0.0
	for _, d := range b.Sets.Dried {
		last = max(last, d.Hours)
	}
	for _, d := range b.Sets.Dried {
		line = append(line, [2]float64{14 + d.Hours/last*(r.W-34), r.H - 12 - d.Whole/hundred*(r.H-30)})
	}
	out := []leaves.Mark{leaves.Poly{At: [][2]float64{{6, 0}, {6, r.H - 6}, {r.W, r.H - 6}}, Edge: inner}, leaves.Poly{At: line, Edge: inner}}
	for _, p := range line {
		out = append(out, leaves.Dot(p[0], p[1], leaves.Round, leaves.Green, 11)...)
	}
	return out
}

// signMap is every place on a small map.
func (b *Book) signMap(r leaves.Room) []leaves.Mark {
	of := geography.Extent{West: -130, South: -47, East: 180, North: 66, Squeeze: 1, MostZoom: 1}
	return dotted(of, b, r)
}

func dotted(of geography.Extent, b *Book, r leaves.Room) []leaves.Mark {
	const size = 6
	view := of.Whole()
	on := of.On(view, int(r.W), int(r.H))
	out := []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: of, View: view, Of: b.Outlines, Edge: 1}}
	for _, d := range b.Dots {
		x, y := on.Pixel(placed(d))
		out = append(out, leaves.Disc{X: x, Y: y, R: size, Fill: red, Edge: 2})
	}
	return out
}

func placed(d crops.Dot) geography.Place { return geography.Place{Lon: d.Lon, Lat: d.Lat} }

// signBars are three kernels as the page of eleven draws them.
func (b *Book) signBars(r leaves.Room) (out []leaves.Mark) {
	names := []string{"Macadamia", "Almond", "Chestnut"}
	each, i := r.H/float64(len(names)), 0
	for _, name := range names {
		for _, k := range b.Larder.Kernels {
			if k.Name != name {
				continue
			}
			x, y := 0.0, each*float64(i)+6
			for _, p := range parted {
				wide := b.Almanac.Foods.One(k.Food).Holds[p.holds] * r.W / hundred
				out = append(out, leaves.Box(x, y, wide, each-14, p.fill, 3))
				x += wide
			}
			out = append(out, leaves.Box(x, y, math.Max(r.W-x, 0), each-14, white, 3))
			i++
		}
	}
	return out
}
