// Code generated from packages/Nima.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // Nima
import "github.com/antlr4-go/antlr/v4"

// BaseNimaListener is a complete listener for a parse tree produced by NimaParser.
type BaseNimaListener struct{}

var _ NimaListener = &BaseNimaListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseNimaListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseNimaListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseNimaListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseNimaListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterPrograma is called when production programa is entered.
func (s *BaseNimaListener) EnterPrograma(ctx *ProgramaContext) {}

// ExitPrograma is called when production programa is exited.
func (s *BaseNimaListener) ExitPrograma(ctx *ProgramaContext) {}

// EnterDeclaracao is called when production Declaracao is entered.
func (s *BaseNimaListener) EnterDeclaracao(ctx *DeclaracaoContext) {}

// ExitDeclaracao is called when production Declaracao is exited.
func (s *BaseNimaListener) ExitDeclaracao(ctx *DeclaracaoContext) {}

// EnterAtribuicao is called when production Atribuicao is entered.
func (s *BaseNimaListener) EnterAtribuicao(ctx *AtribuicaoContext) {}

// ExitAtribuicao is called when production Atribuicao is exited.
func (s *BaseNimaListener) ExitAtribuicao(ctx *AtribuicaoContext) {}

// EnterSeSenao is called when production SeSenao is entered.
func (s *BaseNimaListener) EnterSeSenao(ctx *SeSenaoContext) {}

// ExitSeSenao is called when production SeSenao is exited.
func (s *BaseNimaListener) ExitSeSenao(ctx *SeSenaoContext) {}

// EnterEnquanto is called when production Enquanto is entered.
func (s *BaseNimaListener) EnterEnquanto(ctx *EnquantoContext) {}

// ExitEnquanto is called when production Enquanto is exited.
func (s *BaseNimaListener) ExitEnquanto(ctx *EnquantoContext) {}

// EnterParaIntervalo is called when production ParaIntervalo is entered.
func (s *BaseNimaListener) EnterParaIntervalo(ctx *ParaIntervaloContext) {}

// ExitParaIntervalo is called when production ParaIntervalo is exited.
func (s *BaseNimaListener) ExitParaIntervalo(ctx *ParaIntervaloContext) {}

// EnterDeclaracaoShape is called when production DeclaracaoShape is entered.
func (s *BaseNimaListener) EnterDeclaracaoShape(ctx *DeclaracaoShapeContext) {}

// ExitDeclaracaoShape is called when production DeclaracaoShape is exited.
func (s *BaseNimaListener) ExitDeclaracaoShape(ctx *DeclaracaoShapeContext) {}

// EnterSpawn is called when production Spawn is entered.
func (s *BaseNimaListener) EnterSpawn(ctx *SpawnContext) {}

// ExitSpawn is called when production Spawn is exited.
func (s *BaseNimaListener) ExitSpawn(ctx *SpawnContext) {}

// EnterConverge is called when production Converge is entered.
func (s *BaseNimaListener) EnterConverge(ctx *ConvergeContext) {}

// ExitConverge is called when production Converge is exited.
func (s *BaseNimaListener) ExitConverge(ctx *ConvergeContext) {}

// EnterColor is called when production Color is entered.
func (s *BaseNimaListener) EnterColor(ctx *ColorContext) {}

// ExitColor is called when production Color is exited.
func (s *BaseNimaListener) ExitColor(ctx *ColorContext) {}

// EnterBounce is called when production Bounce is entered.
func (s *BaseNimaListener) EnterBounce(ctx *BounceContext) {}

// ExitBounce is called when production Bounce is exited.
func (s *BaseNimaListener) ExitBounce(ctx *BounceContext) {}

// EnterMaxVelocity is called when production MaxVelocity is entered.
func (s *BaseNimaListener) EnterMaxVelocity(ctx *MaxVelocityContext) {}

// ExitMaxVelocity is called when production MaxVelocity is exited.
func (s *BaseNimaListener) ExitMaxVelocity(ctx *MaxVelocityContext) {}

// EnterWait is called when production Wait is entered.
func (s *BaseNimaListener) EnterWait(ctx *WaitContext) {}

// ExitWait is called when production Wait is exited.
func (s *BaseNimaListener) ExitWait(ctx *WaitContext) {}

// EnterSpawnOption is called when production spawnOption is entered.
func (s *BaseNimaListener) EnterSpawnOption(ctx *SpawnOptionContext) {}

// ExitSpawnOption is called when production spawnOption is exited.
func (s *BaseNimaListener) ExitSpawnOption(ctx *SpawnOptionContext) {}

// EnterCor is called when production cor is entered.
func (s *BaseNimaListener) EnterCor(ctx *CorContext) {}

// ExitCor is called when production cor is exited.
func (s *BaseNimaListener) ExitCor(ctx *CorContext) {}

// EnterBoolLit is called when production boolLit is entered.
func (s *BaseNimaListener) EnterBoolLit(ctx *BoolLitContext) {}

// ExitBoolLit is called when production boolLit is exited.
func (s *BaseNimaListener) ExitBoolLit(ctx *BoolLitContext) {}

// EnterTipo is called when production tipo is entered.
func (s *BaseNimaListener) EnterTipo(ctx *TipoContext) {}

// ExitTipo is called when production tipo is exited.
func (s *BaseNimaListener) ExitTipo(ctx *TipoContext) {}

// EnterBlock is called when production block is entered.
func (s *BaseNimaListener) EnterBlock(ctx *BlockContext) {}

// ExitBlock is called when production block is exited.
func (s *BaseNimaListener) ExitBlock(ctx *BlockContext) {}

// EnterShapeBody is called when production shapeBody is entered.
func (s *BaseNimaListener) EnterShapeBody(ctx *ShapeBodyContext) {}

// ExitShapeBody is called when production shapeBody is exited.
func (s *BaseNimaListener) ExitShapeBody(ctx *ShapeBodyContext) {}

// EnterVariavel is called when production Variavel is entered.
func (s *BaseNimaListener) EnterVariavel(ctx *VariavelContext) {}

// ExitVariavel is called when production Variavel is exited.
func (s *BaseNimaListener) ExitVariavel(ctx *VariavelContext) {}

// EnterParenteses is called when production Parenteses is entered.
func (s *BaseNimaListener) EnterParenteses(ctx *ParentesesContext) {}

// ExitParenteses is called when production Parenteses is exited.
func (s *BaseNimaListener) ExitParenteses(ctx *ParentesesContext) {}

// EnterFuncao is called when production Funcao is entered.
func (s *BaseNimaListener) EnterFuncao(ctx *FuncaoContext) {}

// ExitFuncao is called when production Funcao is exited.
func (s *BaseNimaListener) ExitFuncao(ctx *FuncaoContext) {}

// EnterOuLogico is called when production OuLogico is entered.
func (s *BaseNimaListener) EnterOuLogico(ctx *OuLogicoContext) {}

// ExitOuLogico is called when production OuLogico is exited.
func (s *BaseNimaListener) ExitOuLogico(ctx *OuLogicoContext) {}

// EnterComparacao is called when production Comparacao is entered.
func (s *BaseNimaListener) EnterComparacao(ctx *ComparacaoContext) {}

// ExitComparacao is called when production Comparacao is exited.
func (s *BaseNimaListener) ExitComparacao(ctx *ComparacaoContext) {}

// EnterBooleano is called when production Booleano is entered.
func (s *BaseNimaListener) EnterBooleano(ctx *BooleanoContext) {}

// ExitBooleano is called when production Booleano is exited.
func (s *BaseNimaListener) ExitBooleano(ctx *BooleanoContext) {}

// EnterSomaSub is called when production SomaSub is entered.
func (s *BaseNimaListener) EnterSomaSub(ctx *SomaSubContext) {}

// ExitSomaSub is called when production SomaSub is exited.
func (s *BaseNimaListener) ExitSomaSub(ctx *SomaSubContext) {}

// EnterTexto is called when production Texto is entered.
func (s *BaseNimaListener) EnterTexto(ctx *TextoContext) {}

// ExitTexto is called when production Texto is exited.
func (s *BaseNimaListener) ExitTexto(ctx *TextoContext) {}

// EnterMultDiv is called when production MultDiv is entered.
func (s *BaseNimaListener) EnterMultDiv(ctx *MultDivContext) {}

// ExitMultDiv is called when production MultDiv is exited.
func (s *BaseNimaListener) ExitMultDiv(ctx *MultDivContext) {}

// EnterNegacao is called when production Negacao is entered.
func (s *BaseNimaListener) EnterNegacao(ctx *NegacaoContext) {}

// ExitNegacao is called when production Negacao is exited.
func (s *BaseNimaListener) ExitNegacao(ctx *NegacaoContext) {}

// EnterReal is called when production Real is entered.
func (s *BaseNimaListener) EnterReal(ctx *RealContext) {}

// ExitReal is called when production Real is exited.
func (s *BaseNimaListener) ExitReal(ctx *RealContext) {}

// EnterPi is called when production Pi is entered.
func (s *BaseNimaListener) EnterPi(ctx *PiContext) {}

// ExitPi is called when production Pi is exited.
func (s *BaseNimaListener) ExitPi(ctx *PiContext) {}

// EnterPotencia is called when production Potencia is entered.
func (s *BaseNimaListener) EnterPotencia(ctx *PotenciaContext) {}

// ExitPotencia is called when production Potencia is exited.
func (s *BaseNimaListener) ExitPotencia(ctx *PotenciaContext) {}

// EnterELogico is called when production ELogico is entered.
func (s *BaseNimaListener) EnterELogico(ctx *ELogicoContext) {}

// ExitELogico is called when production ELogico is exited.
func (s *BaseNimaListener) ExitELogico(ctx *ELogicoContext) {}

// EnterNegativo is called when production Negativo is entered.
func (s *BaseNimaListener) EnterNegativo(ctx *NegativoContext) {}

// ExitNegativo is called when production Negativo is exited.
func (s *BaseNimaListener) ExitNegativo(ctx *NegativoContext) {}

// EnterInteiro is called when production Inteiro is entered.
func (s *BaseNimaListener) EnterInteiro(ctx *InteiroContext) {}

// ExitInteiro is called when production Inteiro is exited.
func (s *BaseNimaListener) ExitInteiro(ctx *InteiroContext) {}
