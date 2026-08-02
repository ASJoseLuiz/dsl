package core

import "simlamb/internal"

type ParticleState struct {
	X, Y    float64
	Radius  float64
	Color   string
	State   string
}

type Frame struct {
	Tick      uint64
	Particles []ParticleState
}

type Simulator struct {
	Space *internal.Space
	Dt    float64
	Tick  uint64
}

func (s *Simulator) Step() {
	s.Space.Update(s.Dt)
	s.Tick++
}

func (s *Simulator) Frame() Frame {
	snaps := s.Space.Snapshots()
	particles := make([]ParticleState, len(snaps))
	for i, p := range snaps {
		particles[i] = ParticleState{
			X:      p.X,
			Y:      p.Y,
			Radius: p.Radius,
			Color:  p.Color,
		}
	}
	return Frame{Tick: s.Tick, Particles: particles}
}
