package engine

import (
	"simlamb/core"
	"simlamb/internal"
)

type Engine struct {
	Config    Config
	Runtime   *Runtime
	Simulator *core.Simulator
}

func New(cfg Config) *Engine {
	space := internal.NewSpace(cfg.Width, cfg.Height, cfg.MaxVelocity, cfg.Strength)
	return &Engine{
		Config:  cfg,
		Runtime: NewRuntime(),
		Simulator: &core.Simulator{
			Space: space,
			Dt:    cfg.Dt,
		},
	}
}

func (e *Engine) Step() {
	e.Simulator.Step()
}

func (e *Engine) Frame() core.Frame {
	return e.Simulator.Frame()
}
