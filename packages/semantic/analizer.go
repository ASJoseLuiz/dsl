package semantic

import (
	"fmt"
	"strings"

	"simlamb/internal"
	"simlamb/packages/parser"

	"github.com/antlr4-go/antlr/v4"
)

type SemanticError struct {
	Msg  string
	Line int
	Col  int
}

func (e *SemanticError) String() string {
	return fmt.Sprintf("[linha %d:%d] %s", e.Line, e.Col, e.Msg)
}

type Value struct {
	Type  string
	Value any
}

type Analyzer struct {
	parser.BaseNimaVisitor
	scopes *Scope
	Errors []*SemanticError
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{scopes: NewScope(), Errors: []*SemanticError{}}
}

func (a *Analyzer) Visit(tree antlr.ParseTree) interface{} {
	return tree.Accept(a)
}

func (a *Analyzer) VisitPrograma(ctx *parser.ProgramaContext) interface{} {
	a.scopes.Create()
	for _, inst := range ctx.AllInstrucao() {
		a.Visit(inst)
	}
	a.scopes.Drop()
	return nil
}

func (a *Analyzer) VisitBlock(ctx *parser.BlockContext) interface{} {
	a.scopes.Create()
	defer a.scopes.Drop()
	for _, inst := range ctx.AllInstrucao() {
		a.Visit(inst)
	}
	return nil
}

func (a *Analyzer) VisitDeclaracao(ctx *parser.DeclaracaoContext) interface{} {

	tipo := ctx.Tipo().GetText()
	identificador := ctx.ID().GetText()

	currentScope := a.scopes.GetCurrentScope()

	if _, exists := currentScope.Get(identificador); exists {

		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("Variável '%s' já declarada", identificador),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})

		return nil
	}

	tipoExpr := a.Visit(ctx.Expr()).(string)

	if tipoExpr != tipo {

		a.Errors = append(a.Errors, &SemanticError{
			Msg: fmt.Sprintf(
				"Esperado '%s', encontrado '%s'",
				tipo,
				tipoExpr,
			),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})

		return nil
	}

	currentScope.Add(&Symbol{
		Name: identificador,
		Type: tipo,
		Line: ctx.GetStart().GetLine(),
		Col:  ctx.GetStart().GetColumn(),
	})

	return nil
}

func (a *Analyzer) VisitAtribuicao(ctx *parser.AtribuicaoContext) interface{} {

	identificador := ctx.ID().GetText()

	sym, exists := a.scopes.GetNearestVar(identificador)

	if !exists {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  "Variável " + identificador + " não declarada",
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
		return nil
	}

	if sym.Type == "shape" {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("'%s' é uma shape e não pode receber atribuição", identificador),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
		return nil
	}

	tipoExpr := a.Visit(ctx.Expr()).(string)

	if sym.Type != tipoExpr {
		a.Errors = append(a.Errors, &SemanticError{
			Msg: fmt.Sprintf(
				"Não é possível atribuir um '%s' a uma variável '%s'",
				tipoExpr,
				sym.Type,
			),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}

	return nil
}

func (a *Analyzer) VisitSeSenao(ctx *parser.SeSenaoContext) interface{} {

	tipoCond := a.Visit(ctx.Expr()).(string)

	if tipoCond != "bool" {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  "Condição do 'if' precisa ser uma expressão booleana",
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}

	blocos := ctx.AllBlock()
	a.Visit(blocos[0])
	if len(blocos) > 1 {
		a.Visit(blocos[1])
	}

	return nil
}

func (a *Analyzer) VisitEnquanto(ctx *parser.EnquantoContext) interface{} {

	tipoCond := a.Visit(ctx.Expr()).(string)

	if tipoCond != "bool" {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  "Condição do 'while' precisa ser uma expressão booleana",
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}

	a.Visit(ctx.Block())
	return nil
}

func (a *Analyzer) VisitParaIntervalo(ctx *parser.ParaIntervaloContext) interface{} {

	nome := ctx.ID().GetText()
	exprs := ctx.AllExpr()

	tipoDe := a.Visit(exprs[0]).(string)
	tipoAte := a.Visit(exprs[1]).(string)
	tipoLoop := promover(tipoDe, tipoAte)

	if len(exprs) == 3 {
		tipoStep := a.Visit(exprs[2]).(string)
		tipoLoop = promover(tipoLoop, tipoStep)
	}

	if !numerico(tipoLoop) {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  "Limites do 'for' precisam ser numéricos (int ou float)",
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
		tipoLoop = "int"
	}

	a.scopes.Create()
	a.scopes.GetCurrentScope().Add(&Symbol{
		Name: nome,
		Type: tipoLoop,
		Line: ctx.GetStart().GetLine(),
		Col:  ctx.GetStart().GetColumn(),
	})
	a.Visit(ctx.Block())
	a.scopes.Drop()

	return nil
}

func (a *Analyzer) VisitDeclaracaoShape(ctx *parser.DeclaracaoShapeContext) interface{} {

	ids := ctx.AllID()
	shapeName, param := ids[0].GetText(), ids[1].GetText()

	currentScope := a.scopes.GetCurrentScope()

	if _, exists := currentScope.Get(shapeName); exists {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("Identificador '%s' já declarado", shapeName),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	} else {
		currentScope.Add(&Symbol{
			Name: shapeName,
			Type: "shape",
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}

	a.scopes.Create()
	a.scopes.GetCurrentScope().Add(&Symbol{
		Name: param,
		Type: "float",
		Line: ctx.GetStart().GetLine(),
		Col:  ctx.GetStart().GetColumn(),
	})
	a.Visit(ctx.ShapeBody())
	a.scopes.Drop()

	return nil
}

func (a *Analyzer) VisitShapeBody(ctx *parser.ShapeBodyContext) interface{} {

	exprs := ctx.AllExpr()
	labels := []string{"x", "y"}

	for i, e := range exprs {
		tipo := a.Visit(e).(string)
		if !numerico(tipo) {
			a.Errors = append(a.Errors, &SemanticError{
				Msg:  fmt.Sprintf("Coordenada '%s' precisa ser numérica (int ou float), encontrado '%s'", labels[i], tipo),
				Line: ctx.GetStart().GetLine(),
				Col:  ctx.GetStart().GetColumn(),
			})
		}
	}

	return nil
}

func (a *Analyzer) VisitSpawn(ctx *parser.SpawnContext) interface{} {
	tipoN := a.Visit(ctx.Expr()).(string)
	if !numerico(tipoN) {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("Quantidade de partículas precisa ser numérica, encontrado '%s'", tipoN),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}

	seen := map[string]bool{}
	for _, opt := range ctx.AllSpawnOption() {
		label := opt.GetStart().GetText()
		if seen[label] {
			a.Errors = append(a.Errors, &SemanticError{
				Msg:  fmt.Sprintf("Opção '%s' duplicada em spawn", label),
				Line: opt.GetStart().GetLine(),
				Col:  opt.GetStart().GetColumn(),
			})
			continue
		}
		seen[label] = true

		tipo := a.Visit(opt.Expr()).(string)
		if !numerico(tipo) {
			a.Errors = append(a.Errors, &SemanticError{
				Msg:  fmt.Sprintf("'%s' precisa ser numérico, encontrado '%s'", label, tipo),
				Line: opt.GetStart().GetLine(),
				Col:  opt.GetStart().GetColumn(),
			})
		}
	}

	return nil
}

func (a *Analyzer) VisitSpawnOption(ctx *parser.SpawnOptionContext) interface{} {
	a.Visit(ctx.Expr())
	return nil
}

func (a *Analyzer) VisitConverge(ctx *parser.ConvergeContext) interface{} {

	nome := ctx.ID().GetText()

	sym, exists := a.scopes.GetNearestVar(nome)
	if !exists {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("Shape '%s' não declarada", nome),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	} else if sym.Type != "shape" {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("'%s' não é uma shape (tipo '%s')", nome, sym.Type),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}

	exprs := ctx.AllExpr()
	idx := 0

	if len(exprs) == 3 {
		tipoFrom := a.Visit(exprs[0]).(string)
		tipoTo := a.Visit(exprs[1]).(string)
		if !numerico(tipoFrom) || !numerico(tipoTo) {
			a.Errors = append(a.Errors, &SemanticError{
				Msg:  "Limites do 'converge' precisam ser numéricos (int ou float)",
				Line: ctx.GetStart().GetLine(),
				Col:  ctx.GetStart().GetColumn(),
			})
		}
		idx = 2
	}

	tipoStrength := a.Visit(exprs[idx]).(string)
	if !numerico(tipoStrength) {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("Força ('strength') precisa ser numérica, encontrado '%s'", tipoStrength),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}

	return nil
}

func (a *Analyzer) VisitColor(ctx *parser.ColorContext) interface{} {
	if ctx.Cor() != nil {
		a.Visit(ctx.Cor())
	}
	return nil
}

func (a *Analyzer) VisitCor(ctx *parser.CorContext) interface{} {
	name := strings.ToLower(ctx.GetText())
	if _, err := internal.ResolveColor(name); err != nil {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  err.Error(),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}
	return "color"
}

func (a *Analyzer) VisitBounce(ctx *parser.BounceContext) interface{} {
	if ctx.BoolLit() != nil {
		a.Visit(ctx.BoolLit())
	}
	return nil
}

func (a *Analyzer) VisitBoolLit(ctx *parser.BoolLitContext) interface{} {
	return "bool"
}

func (a *Analyzer) VisitMaxVelocity(ctx *parser.MaxVelocityContext) interface{} {
	tipo := a.Visit(ctx.Expr()).(string)
	if !numerico(tipo) {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("'maxVelocity' precisa ser numérico, encontrado '%s'", tipo),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}
	return nil
}

func (a *Analyzer) VisitWait(ctx *parser.WaitContext) interface{} {

	tipo := a.Visit(ctx.Expr()).(string)
	if !numerico(tipo) {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("'wait' precisa de um valor numérico, encontrado '%s'", tipo),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}

	return nil
}

func (a *Analyzer) VisitParenteses(ctx *parser.ParentesesContext) interface{} {
	return a.Visit(ctx.Expr())
}

func (a *Analyzer) VisitNegativo(ctx *parser.NegativoContext) interface{} {
	tipo := a.Visit(ctx.Expr()).(string)
	if !numerico(tipo) {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("Operador '-' unário não se aplica a '%s'", tipo),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
		return "int"
	}
	return tipo
}

func (a *Analyzer) VisitFuncao(ctx *parser.FuncaoContext) interface{} {
	tipo := a.Visit(ctx.Expr()).(string)
	if !numerico(tipo) {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("Argumento de função matemática precisa ser numérico, encontrado '%s'", tipo),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}
	return "float"
}

func (a *Analyzer) VisitPotencia(ctx *parser.PotenciaContext) interface{} {
	exprs := ctx.AllExpr()
	tipoBase := a.Visit(exprs[0]).(string)
	tipoExp := a.Visit(exprs[1]).(string)
	if !numerico(tipoBase) || !numerico(tipoExp) {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  "Argumentos de 'pow' precisam ser numéricos (int ou float)",
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}
	return "float"
}

func (a *Analyzer) VisitMultDiv(ctx *parser.MultDivContext) interface{} {
	return a.checkAritmetica(ctx.AllExpr(), ctx.GetStart())
}

func (a *Analyzer) VisitSomaSub(ctx *parser.SomaSubContext) interface{} {
	return a.checkAritmetica(ctx.AllExpr(), ctx.GetStart())
}

func (a *Analyzer) checkAritmetica(exprs []parser.IExprContext, start interface{ GetLine() int; GetColumn() int }) string {
	tl := a.Visit(exprs[0]).(string)
	tr := a.Visit(exprs[1]).(string)

	if !numerico(tl) || !numerico(tr) {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("Operadores aritméticos só são suportados entre 'int'/'float' (encontrado '%s' e '%s')", tl, tr),
			Line: start.GetLine(),
			Col:  start.GetColumn(),
		})
		return "int"
	}
	return promover(tl, tr)
}

func (a *Analyzer) VisitComparacao(ctx *parser.ComparacaoContext) interface{} {
	exprs := ctx.AllExpr()
	tl := a.Visit(exprs[0]).(string)
	tr := a.Visit(exprs[1]).(string)

	if tl != tr && !(numerico(tl) && numerico(tr)) {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("Comparação entre tipos incompatíveis ('%s' e '%s')", tl, tr),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}
	return "bool"
}

func (a *Analyzer) VisitNegacao(ctx *parser.NegacaoContext) interface{} {
	tipo := a.Visit(ctx.Expr()).(string)
	if tipo != "bool" {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  "Operador 'not' só se aplica a expressões booleanas",
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
	}
	return "bool"
}

func (a *Analyzer) VisitELogico(ctx *parser.ELogicoContext) interface{} {
	return a.checkLogico(ctx.AllExpr(), ctx.GetStart())
}

func (a *Analyzer) VisitOuLogico(ctx *parser.OuLogicoContext) interface{} {
	return a.checkLogico(ctx.AllExpr(), ctx.GetStart())
}

func (a *Analyzer) checkLogico(exprs []parser.IExprContext, start interface{ GetLine() int; GetColumn() int }) string {
	tl := a.Visit(exprs[0]).(string)
	tr := a.Visit(exprs[1]).(string)

	if tl != "bool" || tr != "bool" {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  "Operadores 'and'/'or' exigem operandos booleanos",
			Line: start.GetLine(),
			Col:  start.GetColumn(),
		})
	}
	return "bool"
}

func (a *Analyzer) VisitPi(ctx *parser.PiContext) interface{} {
	return "float"
}

func (a *Analyzer) VisitInteiro(ctx *parser.InteiroContext) interface{} {
	return "int"
}

func (a *Analyzer) VisitReal(ctx *parser.RealContext) interface{} {
	return "float"
}

func (a *Analyzer) VisitTexto(ctx *parser.TextoContext) interface{} {
	return "string"
}

func (a *Analyzer) VisitBooleano(ctx *parser.BooleanoContext) interface{} {
	return "bool"
}

func (a *Analyzer) VisitVariavel(ctx *parser.VariavelContext) interface{} {

	nome := ctx.ID().GetText()

	sym, ok := a.scopes.GetNearestVar(nome)

	if !ok {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  "Variável não declarada",
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
		return "int"
	}

	if sym.Type == "shape" {
		a.Errors = append(a.Errors, &SemanticError{
			Msg:  fmt.Sprintf("'%s' é uma shape e não pode ser usada como valor", nome),
			Line: ctx.GetStart().GetLine(),
			Col:  ctx.GetStart().GetColumn(),
		})
		return "int"
	}

	return sym.Type
}

func numerico(t string) bool {
	return t == "int" || t == "float"
}

func promover(a, b string) string {
	if a == "float" || b == "float" {
		return "float"
	}
	return "int"
}