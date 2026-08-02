package engine

import (
	"math"

	"simlamb/internal"
)

type Shape interface {
	Sample(n int, from, to float64) []internal.Vec2
}

type ParametricShape struct {
	Name string
	Eval func(t float64) internal.Vec2
}

func (p ParametricShape) Sample(n int, from, to float64) []internal.Vec2 {
	points := make([]internal.Vec2, n)
	span := to - from
	for i := 0; i < n; i++ {
		t := from
		if n > 1 {
			t = from + (float64(i)/float64(n-1))*span
		}
		points[i] = p.Eval(t)
	}
	return points
}

func CircleShape(cx, cy, radius float64) Shape {
	return ParametricShape{
		Name: "circle",
		Eval: func(t float64) internal.Vec2 {
			return internal.Vec2{
				X: cx + math.Cos(t)*radius,
				Y: cy + math.Sin(t)*radius,
			}
		},
	}
}
