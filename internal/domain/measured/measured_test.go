package measured

import (
	"math"
	"testing"
)

func TestABatch(t *testing.T) {
	t.Parallel()
	b := Batch{Values: []float64{3, 1, 8}}
	if b.Least() != 1 || b.Most() != 8 || b.Mean() != 4 {
		t.Errorf("the least is %v, the most %v, the mean %v", b.Least(), b.Most(), b.Mean())
	}
}

// FR-033, FR-037: the wall is the sum of its layers; the best batch is the one of which most came out whole.
func TestSets(t *testing.T) {
	t.Parallel()
	s := &Sets{Layers: []Layer{{Deep: 800}, {Deep: 1270}, {Deep: 30}}, Dried: []Dried{{Hours: 1, Whole: 50}, {Hours: 24, Whole: 92}, {Hours: 48, Whole: 76}}, Cracked: []Cracked{{Name: "Pecan", Nut: "nut/pecan", Force: 323}}}
	if d := s.Deep(); math.Abs(d-2.1) > 1e-9 {
		t.Errorf("the wall is %v mm", d)
	}
	if b := s.Best(); b.Hours != 24 {
		t.Errorf("the best is %+v", b)
	}
	if c, has := s.CrackedAs("nut/pecan"); !has || c.Force != 323 {
		t.Errorf("a pecan takes %+v", c)
	}
	if _, has := s.CrackedAs("nut/none"); has {
		t.Error("a nut nobody tried has a force")
	}
}
