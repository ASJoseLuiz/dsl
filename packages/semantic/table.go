package semantic

type SymbolTable struct {
	table map[string]*Symbol
}

func NewSymbolTable() *SymbolTable {
	return &SymbolTable{table: make(map[string]*Symbol)}
}

func (t *SymbolTable) Add(sym *Symbol) {
	t.table[sym.Name] = sym
}

func (t *SymbolTable) Get(key string) (*Symbol, bool) {
	sym, ok := t.table[key]
	return sym, ok
}