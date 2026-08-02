package engine

import (
	"time"

	"simlamb/internal"
)

type SpawnParams struct {
	Count        int
	Radius       float64
	Velocity     float64
	Acceleration float64 
}

func (e *Engine) SetColor(name string) error {
	hex, err := internal.ResolveColor(name)
	if err != nil {
		return err
	}
	e.Simulator.Space.SetColor(hex)
	return nil
}

func (e *Engine) SetBounce(enabled bool) {
	e.Simulator.Space.SetBounce(enabled)
}

func (e *Engine) SetMaxVelocity(max float64) {
	e.Simulator.Space.SetMaxVelocity(max)
}

func (e *Engine) Spawn(params SpawnParams) {
	radius := params.Radius
	if radius <= 0 {
		radius = e.Config.DefaultRadius
	}
	velocity := e.Config.InitialVelocity
	if params.Velocity >= 0 {
		velocity = params.Velocity
	}
	acceleration := e.Config.InitialAcceleration
	if params.Acceleration >= 0 {
		acceleration = params.Acceleration
	}
	e.Simulator.Space.Spawn(params.Count, radius, acceleration, velocity, e.Config.Dt)
}

func (e *Engine) RegisterShape(name string, shape Shape) {
	e.Runtime.Shapes[name] = shape
}

func (e *Engine) Converge(name string, from, to, strength float64) {
	shape, ok := e.Runtime.Shapes[name]
	if !ok {
		return
	}
	if strength <= 0 {
		strength = e.Config.Strength
	}
	e.Simulator.Space.SetStrength(strength)
	e.Simulator.Space.Converge(func(n int) []internal.Vec2 {
		return shape.Sample(n, from, to)
	})
}

func (e *Engine) Wait(seconds float64) {
	time.Sleep(time.Duration(seconds * float64(time.Second)))
}
