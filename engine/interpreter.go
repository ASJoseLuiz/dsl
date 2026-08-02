package engine

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"simlamb/internal"
	"simlamb/packages/parser"

	"github.com/antlr4-go/antlr/v4"
)

type Interpreter struct {
	parser.BaseNimaVisitor
	engine *Engine
}

func NewInterpreter(e *Engine) *Interpreter {
	return &Interpreter{engine: e}
}

func (i *Interpreter) Visit(tree antlr.ParseTree) interface{} {
	return tree.Accept(i)
}

func (i *Interpreter) VisitPrograma(ctx *parser.ProgramaContext) interface{} {
	for _, inst := range ctx.AllInstrucao() {
		i.Visit(inst)
	}
	return nil
}

func (i *Interpreter) VisitBlock(ctx *parser.BlockContext) interface{} {
	for _, inst := range ctx.AllInstrucao() {
		i.Visit(inst)
	}
	return nil
}

func (i *Interpreter) VisitDeclaracao(ctx *parser.DeclaracaoContext) interface{} {
	name := ctx.ID().GetText()
	val := i.evalExpr(ctx.Expr())
	i.engine.Runtime.Variables[name] = val
	return nil
}

func (i *Interpreter) VisitAtribuicao(ctx *parser.AtribuicaoContext) interface{} {
	name := ctx.ID().GetText()
	i.engine.Runtime.Variables[name] = i.evalExpr(ctx.Expr())
	return nil
}

func (i *Interpreter) VisitSeSenao(ctx *parser.SeSenaoContext) interface{} {
	if i.evalExpr(ctx.Expr()).AsBool() {
		i.Visit(ctx.Block(0))
	} else if len(ctx.AllBlock()) > 1 {
		i.Visit(ctx.Block(1))
	}
	return nil
}

func (i *Interpreter) VisitEnquanto(ctx *parser.EnquantoContext) interface{} {
	for i.evalExpr(ctx.Expr()).AsBool() {
		i.Visit(ctx.Block())
	}
	return nil
}

func (i *Interpreter) VisitParaIntervalo(ctx *parser.ParaIntervaloContext) interface{} {
	name := ctx.ID().GetText()
	exprs := ctx.AllExpr()

	from := i.evalExpr(exprs[0]).AsFloat()
	to := i.evalExpr(exprs[1]).AsFloat()
	step := 1.0
	if len(exprs) == 3 {
		step = i.evalExpr(exprs[2]).AsFloat()
	}
	if step == 0 {
		return nil
	}

	saved, had := i.engine.Runtime.Variables[name]
	for v := from; (step > 0 && v <= to) || (step < 0 && v >= to); v += step {
		i.engine.Runtime.Variables[name] = floatVal(v)
		i.Visit(ctx.Block())
	}
	if had {
		i.engine.Runtime.Variables[name] = saved
	} else {
		delete(i.engine.Runtime.Variables, name)
	}
	return nil
}

func (i *Interpreter) VisitDeclaracaoShape(ctx *parser.DeclaracaoShapeContext) interface{} {
	ids := ctx.AllID()
	name, param := ids[0].GetText(), ids[1].GetText()
	exprs := ctx.ShapeBody().AllExpr()

	i.engine.RegisterShape(name, ParametricShape{
		Name: name,
		Eval: func(t float64) internal.Vec2 {
			saved, had := i.engine.Runtime.Variables[param]
			i.engine.Runtime.Variables[param] = floatVal(t)
			x := i.evalExpr(exprs[0]).AsFloat()
			y := i.evalExpr(exprs[1]).AsFloat()
			if had {
				i.engine.Runtime.Variables[param] = saved
			} else {
				delete(i.engine.Runtime.Variables, param)
			}
			return internal.Vec2{X: x, Y: y}
		},
	})
	return nil
}

func (i *Interpreter) VisitSpawn(ctx *parser.SpawnContext) interface{} {
	count := int(i.evalExpr(ctx.Expr()).AsFloat())

	params := SpawnParams{
		Count:        count,
		Radius:       -1,
		Velocity:     -1,
		Acceleration: -1,
	}

	for _, opt := range ctx.AllSpawnOption() {
		val := i.evalExpr(opt.Expr()).AsFloat()
		switch spawnOptionName(opt) {
		case "radius":
			params.Radius = val
		case "velocity":
			params.Velocity = val
		case "acceleration":
			params.Acceleration = val
		}
	}

	i.engine.Spawn(params)
	return nil
}

func spawnOptionName(opt parser.ISpawnOptionContext) string {
	for _, child := range opt.GetChildren() {
		if t, ok := child.(antlr.TerminalNode); ok {
			name := strings.ToLower(t.GetText())
			switch name {
			case "radius", "velocity", "acceleration":
				return name
			}
		}
	}
	return ""
}

func (i *Interpreter) VisitBounce(ctx *parser.BounceContext) interface{} {
	if ctx.BoolLit() == nil {
		return nil
	}
	enabled := ctx.BoolLit().GetStart().GetText() == "true"
	i.engine.SetBounce(enabled)
	return nil
}

func (i *Interpreter) VisitMaxVelocity(ctx *parser.MaxVelocityContext) interface{} {
	i.engine.SetMaxVelocity(i.evalExpr(ctx.Expr()).AsFloat())
	return nil
}

func (i *Interpreter) VisitConverge(ctx *parser.ConvergeContext) interface{} {
	name := ctx.ID().GetText()
	exprs := ctx.AllExpr()
	from := 0.0
	to := 2 * math.Pi
	idx := 0

	if len(exprs) == 3 {
		from = i.evalExpr(exprs[0]).AsFloat()
		to = i.evalExpr(exprs[1]).AsFloat()
		idx = 2
	}

	strength := i.evalExpr(exprs[idx]).AsFloat()
	i.engine.Converge(name, from, to, strength)
	return nil
}

func (i *Interpreter) VisitWait(ctx *parser.WaitContext) interface{} {
	seconds := i.evalExpr(ctx.Expr()).AsFloat()
	i.engine.Wait(seconds)
	return nil
}

func (i *Interpreter) evalExpr(ctx parser.IExprContext) Value {
	if ctx == nil {
		return floatVal(0)
	}
	return i.Visit(ctx).(Value)
}

func (i *Interpreter) VisitParenteses(ctx *parser.ParentesesContext) interface{} {
	return i.evalExpr(ctx.Expr())
}

func (i *Interpreter) VisitNegativo(ctx *parser.NegativoContext) interface{} {
	v := i.evalExpr(ctx.Expr())
	if v.Kind == KindInt {
		return Value{Kind: KindInt, Int: -v.Int}
	}
	return floatVal(-v.AsFloat())
}

func (i *Interpreter) VisitFuncao(ctx *parser.FuncaoContext) interface{} {
	arg := i.evalExpr(ctx.Expr()).AsFloat()
	fn := ctx.GetChild(0).(antlr.TerminalNode).GetText()
	switch fn {
	case "sin":
		return floatVal(math.Sin(arg))
	case "cos":
		return floatVal(math.Cos(arg))
	case "sqrt":
		return floatVal(math.Sqrt(arg))
	case "abs":
		return floatVal(math.Abs(arg))
	default:
		return floatVal(0)
	}
}

func (i *Interpreter) VisitPotencia(ctx *parser.PotenciaContext) interface{} {
	exprs := ctx.AllExpr()
	base := i.evalExpr(exprs[0]).AsFloat()
	exp := i.evalExpr(exprs[1]).AsFloat()
	return floatVal(math.Pow(base, exp))
}

func (i *Interpreter) VisitMultDiv(ctx *parser.MultDivContext) interface{} {
	exprs := ctx.AllExpr()
	left := i.evalExpr(exprs[0]).AsFloat()
	right := i.evalExpr(exprs[1]).AsFloat()
	if ctx.GetOp().GetText() == "*" {
		return floatVal(left * right)
	}
	if right == 0 {
		return floatVal(0)
	}
	return floatVal(left / right)
}

func (i *Interpreter) VisitSomaSub(ctx *parser.SomaSubContext) interface{} {
	exprs := ctx.AllExpr()
	left := i.evalExpr(exprs[0]).AsFloat()
	right := i.evalExpr(exprs[1]).AsFloat()
	if ctx.GetOp().GetText() == "+" {
		return floatVal(left + right)
	}
	return floatVal(left - right)
}

func (i *Interpreter) VisitComparacao(ctx *parser.ComparacaoContext) interface{} {
	exprs := ctx.AllExpr()
	left := i.evalExpr(exprs[0])
	right := i.evalExpr(exprs[1])

	if left.Kind == KindString || right.Kind == KindString {
		ls, rs := left.Str, right.Str
		switch ctx.GetOp().GetText() {
		case "==":
			return boolVal(ls == rs)
		case "!=":
			return boolVal(ls != rs)
		default:
			return boolVal(false)
		}
	}

	lf, rf := left.AsFloat(), right.AsFloat()
	switch ctx.GetOp().GetText() {
	case "<":
		return boolVal(lf < rf)
	case ">":
		return boolVal(lf > rf)
	case "==":
		return boolVal(lf == rf)
	case "!=":
		return boolVal(lf != rf)
	case ">=":
		return boolVal(lf >= rf)
	case "<=":
		return boolVal(lf <= rf)
	default:
		return boolVal(false)
	}
}

func (i *Interpreter) VisitNegacao(ctx *parser.NegacaoContext) interface{} {
	return boolVal(!i.evalExpr(ctx.Expr()).AsBool())
}

func (i *Interpreter) VisitELogico(ctx *parser.ELogicoContext) interface{} {
	exprs := ctx.AllExpr()
	return boolVal(i.evalExpr(exprs[0]).AsBool() && i.evalExpr(exprs[1]).AsBool())
}

func (i *Interpreter) VisitOuLogico(ctx *parser.OuLogicoContext) interface{} {
	exprs := ctx.AllExpr()
	return boolVal(i.evalExpr(exprs[0]).AsBool() || i.evalExpr(exprs[1]).AsBool())
}

func (i *Interpreter) VisitPi(ctx *parser.PiContext) interface{} {
	return floatVal(math.Pi)
}

func (i *Interpreter) VisitInteiro(ctx *parser.InteiroContext) interface{} {
	n, _ := strconv.ParseInt(ctx.GetText(), 10, 64)
	return Value{Kind: KindInt, Int: n}
}

func (i *Interpreter) VisitReal(ctx *parser.RealContext) interface{} {
	f, _ := strconv.ParseFloat(ctx.GetText(), 64)
	return floatVal(f)
}

func (i *Interpreter) VisitTexto(ctx *parser.TextoContext) interface{} {
	raw := ctx.GetText()
	return Value{Kind: KindString, Str: strings.Trim(raw, `"`)}
}

func (i *Interpreter) VisitBooleano(ctx *parser.BooleanoContext) interface{} {
	return boolVal(ctx.GetText() == "true")
}

func (i *Interpreter) VisitVariavel(ctx *parser.VariavelContext) interface{} {
	name := ctx.ID().GetText()
	val, ok := i.engine.Runtime.Variables[name]
	if !ok {
		panic(fmt.Sprintf("variável '%s' não definida", name))
	}
	return val
}

func floatVal(f float64) Value {
	return Value{Kind: KindFloat, Float: f}
}

func boolVal(b bool) Value {
	return Value{Kind: KindBool, Bool: b}
}
