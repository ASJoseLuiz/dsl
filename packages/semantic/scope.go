package semantic

type Scope struct {
	stack []*SymbolTable
}

func NewScope() *Scope {
	return &Scope{stack: []*SymbolTable{}}
}

func (s *Scope) Create() {
	s.stack = append(s.stack, NewSymbolTable())
}

func (s *Scope) Drop() {
	s.stack = s.stack[:len(s.stack)-1]
}

func (s *Scope) GetCurrentScope() *SymbolTable {
	return s.stack[len(s.stack)-1]
}

func (s *Scope) GetNearestVar(key string) (*Symbol, bool) {
	for i := len(s.stack) - 1; i >= 0; i-- {
		if sym, ok := s.stack[i].Get(key); ok {
			return sym, true
		}
	}
	return nil, false
}