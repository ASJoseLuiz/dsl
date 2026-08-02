package engine

type Config struct {
	Width               float64
	Height              float64
	Dt                  float64
	MaxVelocity         float64
	DefaultRadius       float64
	Strength            float64
	InitialAcceleration float64
	InitialVelocity     float64
}

func DefaultConfig() Config {
	return Config{
		Width:               1920,
		Height:              1080,
		Dt:                  1.0 / 60.0,
		MaxVelocity:         40,
		DefaultRadius:       6,
		Strength:            80,
		InitialAcceleration: 5,
		InitialVelocity:     15,
	}
}
