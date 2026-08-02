package internal

import "math"

type Vec2 struct {
	X float64
	Y float64
}

type vec2d struct {
	x float64
	y float64
}

func (v vec2d) toVec2() Vec2 {
	return Vec2{X: v.x, Y: v.y}
}

func fromVec2(v Vec2) vec2d {
	return vec2d{x: v.X, y: v.Y}
}

func (v vec2d) Scale(s float64) vec2d {
	return vec2d{x: v.x * s, y: v.y * s}
}

func (v vec2d) Length() float64 {
	return math.Sqrt(v.x*v.x + v.y*v.y)
}

func (v vec2d) Normalize() vec2d {
	length := v.Length()
	if length == 0 {
		return vec2d{}
	}
	return vec2d{x: v.x / length, y: v.y / length}
}

func Add(a, b vec2d) vec2d {
	return vec2d{x: a.x + b.x, y: a.y + b.y}
}

func Sub(a, b vec2d) vec2d {
	return vec2d{x: a.x - b.x, y: a.y - b.y}
}

func Dot(a, b vec2d) float64 {
	return a.x*b.x + a.y*b.y
}

func Distance(a, b vec2d) float64 {
	dx := a.x - b.x
	dy := a.y - b.y
	return math.Sqrt(dx*dx + dy*dy)
}

func (v vec2d) Limit(max float64) vec2d {
	if v.Length() > max {
		return v.Normalize().Scale(max)
	}
	return v
}
