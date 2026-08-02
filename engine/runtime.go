package engine

type ValueKind string

const (
	KindInt    ValueKind = "int"
	KindFloat  ValueKind = "float"
	KindString ValueKind = "string"
	KindBool   ValueKind = "bool"
)

type Value struct {
	Kind  ValueKind
	Int   int64
	Float float64
	Str   string
	Bool  bool
}

func (v Value) AsFloat() float64 {
	switch v.Kind {
	case KindInt:
		return float64(v.Int)
	case KindFloat:
		return v.Float
	default:
		return 0
	}
}

func (v Value) AsBool() bool {
	return v.Kind == KindBool && v.Bool
}

type Runtime struct {
	Variables map[string]Value
	Shapes    map[string]Shape
}

func NewRuntime() *Runtime {
	return &Runtime{
		Variables: make(map[string]Value),
		Shapes:    make(map[string]Shape),
	}
}
