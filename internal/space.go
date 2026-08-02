package internal

import "math/rand/v2"

type ParticleSnapshot struct {
	X, Y     float64
	Radius   float64
	Color    string
}

type Space struct {
	particles   []Particle
	width       float64
	height      float64
	maxVelocity float64
	strength    float64
	bounce      bool
	color       string
}

func NewSpace(width, height, maxVelocity, strength float64) *Space {
	return &Space{
		width:       width,
		height:      height,
		maxVelocity: maxVelocity,
		strength:    strength,
		bounce:      true,
		color:       "#7F77DD",
	}
}

func (s *Space) SetColor(color string) {
	s.color = color
}

func (s *Space) SetBounce(enabled bool) {
	s.bounce = enabled
}

func (s *Space) SetMaxVelocity(max float64) {
	if max > 0 {
		s.maxVelocity = max
	}
}

func (s *Space) Spawn(count int, radius, acceleration, velocity, dt float64) {
	for i := 0; i < count; i++ {
		vel := vec2d{
			(rand.Float64()*2 - 1) * velocity,
			(rand.Float64()*2 - 1) * velocity,
		}
		kick := vec2d{
			(rand.Float64()*2 - 1) * acceleration,
			(rand.Float64()*2 - 1) * acceleration,
		}
		vel = Add(vel, kick.Scale(dt))

		s.particles = append(s.particles, Particle{
			position:     vec2d{rand.Float64() * s.width, rand.Float64() * s.height},
			velocity:     vel,
			acceleration: vec2d{},
			radius:       radius,
			color:        s.color,
		})
	}
}

func (s *Space) SetStrength(strength float64) {
	s.strength = strength
}

func (s *Space) Update(dt float64) {
	for i := range s.particles {
		s.particles[i].acceleration = vec2d{}
		s.particles[i].Update(dt, s.strength)
		if s.bounce {
			s.particles[i].ApplyBounce(s.width, s.height)
		}
		s.particles[i].ApplyVelocityLimit(s.maxVelocity)
	}
}

func (s *Space) Converge(sample func(n int) []Vec2) {
	n := len(s.particles)
	points := sample(n)
	for i := range s.particles {
		s.particles[i].behavior = BehaviorConverge
		s.particles[i].target = fromVec2(points[i])
	}
}

func (s *Space) Snapshots() []ParticleSnapshot {
	out := make([]ParticleSnapshot, len(s.particles))
	for i, p := range s.particles {
		out[i] = ParticleSnapshot{
			X:      p.position.x,
			Y:      p.position.y,
			Radius: p.radius,
			Color:  p.color,
		}
	}
	return out
}
