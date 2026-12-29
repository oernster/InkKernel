package application

import (
	"math"

	"remarkablepro-common/application/leaves"
)

// The fills that mean one thing on every page.
var (
	white  = leaves.Fill{Hue: leaves.White}
	black  = leaves.Fill{Hue: leaves.Black}
	yellow = leaves.Fill{Hue: leaves.Yellow}
	cyan   = leaves.Fill{Hue: leaves.Cyan}
	red    = leaves.Fill{Hue: leaves.Red}
	green  = leaves.Fill{Hue: leaves.Green}
	orange = leaves.Fill{Hue: leaves.Orange}
	shellF = leaves.Fill{Hue: leaves.Grey, Pattern: "up"}

	fatFill     = yellow
	proteinFill = leaves.Fill{Hue: leaves.Red, Pattern: "level"}
	carbFill    = leaves.Fill{Hue: leaves.Green, Pattern: "grid"}
	waterFill   = cyan
)

// filled is a shape through some points with its fill and its edge.
func filled(at [][2]float64, fill leaves.Fill, edge float64) leaves.Poly {
	return leaves.Poly{At: at, Fill: &fill, Edge: edge}
}

// oval is one turned by an angle, as points.
func oval(x, y, wide, tall, turn float64) (out [][2]float64) {
	const points = 40
	for i := range points + 1 {
		a := 2 * math.Pi * float64(i) / points
		dx, dy := wide*math.Cos(a), tall*math.Sin(a)
		out = append(out, [2]float64{x + dx*math.Cos(turn) - dy*math.Sin(turn), y + dx*math.Sin(turn) + dy*math.Cos(turn)})
	}
	return out
}

// egg is an oval that lies level, filled.
func egg(x, y, wide, tall float64, fill leaves.Fill, edge float64) leaves.Poly {
	return filled(oval(x, y, wide, tall, 0), fill, edge)
}

// bent is a line that swings from one point past another to a third.
func bent(a, b, c [2]float64) (out [][2]float64) {
	const steps = 14
	for i := range steps + 1 {
		t := float64(i) / steps
		u := 1 - t
		out = append(out, [2]float64{u*u*a[0] + 2*u*t*b[0] + t*t*c[0], u*u*a[1] + 2*u*t*b[1] + t*t*c[1]})
	}
	return out
}

// swung is a line from one point past two others to a fourth.
func swung(a, b, c, d [2]float64) (out [][2]float64) {
	const steps = 18
	for i := range steps + 1 {
		t := float64(i) / steps
		u := 1 - t
		p := [2]float64{}
		for k := range p {
			p[k] = u*u*u*a[k] + 3*u*u*t*b[k] + 3*u*t*t*c[k] + t*t*t*d[k]
		}
		out = append(out, p)
	}
	return out
}

func joined(of ...[][2]float64) (out [][2]float64) {
	for _, p := range of {
		out = append(out, p...)
	}
	return out
}

// arrow is a line that ends in a point, black round its hue; an empty hue is black throughout.
func arrow(at [][2]float64, hue string, wide float64) (out []leaves.Mark) {
	const rim, head = 6, 2.4
	n := len(at)
	a, b := at[n-2], at[n-1]
	long := math.Hypot(b[0]-a[0], b[1]-a[1])
	dx, dy := (b[0]-a[0])/long, (b[1]-a[1])/long
	size := wide * head
	foot := [2]float64{b[0] - dx*size, b[1] - dy*size}
	line := append(append([][2]float64(nil), at[:n-1]...), foot)
	point := [][2]float64{b, {foot[0] - dy*size*.7, foot[1] + dx*size*.7}, {foot[0] + dy*size*.7, foot[1] - dx*size*.7}, b}
	if hue == "" {
		return []leaves.Mark{leaves.Poly{At: line, Edge: wide}, filled(point, black, 1)}
	}
	return []leaves.Mark{leaves.Poly{At: line, Edge: wide + rim}, leaves.Poly{At: line, Edge: wide, Ink: hue}, filled(point, leaves.Fill{Hue: hue}, rim/2)}
}

// The words of a drawing: how high its letters are and how small they may become.
const smallest = 30

// word is a line of words in a drawing.
func word(words string, x, y float64, px int, looks leaves.Looks, anchor leaves.Anchor, room float64) leaves.Text {
	return leaves.Text{Words: words, X: x, Y: y, Px: px, Least: smallest, Looks: looks, Anchor: anchor, Room: room}
}

// theirs is a name of the reader's in a drawing, which may be of any length: made shorter for show where it does not go.
func theirs(name string, x, y float64, px int, room float64) leaves.Text {
	out := word(name, x, y, px, leaves.Bold, leaves.Start, room)
	out.Cut = true
	return out
}

// across is a value as a bar that lies, with its name before it and its figure behind it. Spread, where there is one,
// is a line through the end of the bar.
type across struct {
	name, under, said string
	value             float64
	fill              *leaves.Fill
	act               leaves.Act
}

// barred are bars that lie: how much room their names and their figures take, what a whole bar stands for and how
// deep each is at the least and at the most.
type barred struct {
	left, right, top float64
	fill             leaves.Fill
	low, most        int
	weight           float64
}

func (o barred) of(of []across) leaves.Draw {
	return leaves.Draw{Low: o.low * len(of), Most: o.most * len(of), Weight: o.weight, What: func(r leaves.Room) (out []leaves.Mark) {
		each := r.H / float64(len(of))
		for i, v := range of {
			out = append(out, o.one(v, each*float64(i), each, r)...)
		}
		return out
	}}
}

func (o barred) one(v across, y, each float64, r leaves.Room) (out []leaves.Mark) {
	const gap, px, small, drop, edge, deepest, two = 14, 38, 32, 13, 4, 56, 26
	wide := r.W - o.left - o.right
	mid := y + each/2
	if v.under == "" {
		out = append(out, word(v.name, 0, mid+drop, px, leaves.Bold, leaves.Start, o.left-gap))
	} else {
		out = append(out, word(v.name, 0, mid-drop/2, px, leaves.Bold, leaves.Start, o.left-gap), word(v.under, 0, mid+small, small, leaves.Plain, leaves.Start, o.left-gap))
	}
	deep, fill := min(each-gap, deepest), o.fill
	if v.fill != nil {
		fill = *v.fill
	}
	x := o.left + wide*v.value/o.top + gap
	out = append(out, leaves.Box(o.left, mid-deep/2, wide*v.value/o.top, deep, fill, edge), word(v.said, x, mid+drop, px, leaves.Bold, leaves.Start, r.W-x-two))
	if v.act.Does() {
		out = append(out, leaves.Poly{At: [][2]float64{{r.W - two, mid - gap}, {r.W - two/2, mid}, {r.W - two, mid + gap}}, Edge: edge + 1}, leaves.Line(0, y+each, r.W, y+each, 2, leaves.Grey), leaves.Tap{Y: y, W: r.W, H: each, Act: v.act})
	}
	return out
}
