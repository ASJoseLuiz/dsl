package internal

type Behavior int

const (
	BehaviorIdle Behavior = iota
	BehaviorRandomWalk
	BehaviorConverge
)

type Particle struct {
	position     vec2d
	velocity     vec2d
	acceleration vec2d
	radius       float64
	color        string
	behavior     Behavior
	target       vec2d
}

func (p *Particle) Update(dt, strength float64) {
	switch p.behavior {
	case BehaviorConverge:
		p.MoveToward(strength)
	case BehaviorRandomWalk:
		p.ApplyRandomWalk()
	}
	p.velocity = Add(p.velocity, p.acceleration.Scale(dt))
	p.position = Add(p.position, p.velocity.Scale(dt))
}

func (p *Particle) ApplyBounce(width, height float64) {
	if p.position.x < 0 {
		p.position.x = -p.position.x
		p.velocity.x = -p.velocity.x
	} else if p.position.x > width {
		p.position.x = 2*width - p.position.x
		p.velocity.x = -p.velocity.x
	}

	if p.position.y < 0 {
		p.position.y = -p.position.y
		p.velocity.y = -p.velocity.y
	} else if p.position.y > height {
		p.position.y = 2*height - p.position.y
		p.velocity.y = -p.velocity.y
	}
}

func (p *Particle) ApplyVelocityLimit(max float64) {
	p.velocity = p.velocity.Limit(max)
}

func (p *Particle) ApplyRandomWalk() {}

func (p *Particle) MoveToward(strength float64) {
	direction := Sub(p.target, p.position).Normalize()
	p.acceleration = direction.Scale(strength)
}
