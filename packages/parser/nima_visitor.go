// Code generated from packages/Nima.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // Nima
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by NimaParser.
type NimaVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by NimaParser#programa.
	VisitPrograma(ctx *ProgramaContext) interface{}

	// Visit a parse tree produced by NimaParser#Declaracao.
	VisitDeclaracao(ctx *DeclaracaoContext) interface{}

	// Visit a parse tree produced by NimaParser#Atribuicao.
	VisitAtribuicao(ctx *AtribuicaoContext) interface{}

	// Visit a parse tree produced by NimaParser#SeSenao.
	VisitSeSenao(ctx *SeSenaoContext) interface{}

	// Visit a parse tree produced by NimaParser#Enquanto.
	VisitEnquanto(ctx *EnquantoContext) interface{}

	// Visit a parse tree produced by NimaParser#ParaIntervalo.
	VisitParaIntervalo(ctx *ParaIntervaloContext) interface{}

	// Visit a parse tree produced by NimaParser#DeclaracaoShape.
	VisitDeclaracaoShape(ctx *DeclaracaoShapeContext) interface{}

	// Visit a parse tree produced by NimaParser#Spawn.
	VisitSpawn(ctx *SpawnContext) interface{}

	// Visit a parse tree produced by NimaParser#Converge.
	VisitConverge(ctx *ConvergeContext) interface{}

	// Visit a parse tree produced by NimaParser#Color.
	VisitColor(ctx *ColorContext) interface{}

	// Visit a parse tree produced by NimaParser#Bounce.
	VisitBounce(ctx *BounceContext) interface{}

	// Visit a parse tree produced by NimaParser#MaxVelocity.
	VisitMaxVelocity(ctx *MaxVelocityContext) interface{}

	// Visit a parse tree produced by NimaParser#Wait.
	VisitWait(ctx *WaitContext) interface{}

	// Visit a parse tree produced by NimaParser#spawnOption.
	VisitSpawnOption(ctx *SpawnOptionContext) interface{}

	// Visit a parse tree produced by NimaParser#cor.
	VisitCor(ctx *CorContext) interface{}

	// Visit a parse tree produced by NimaParser#boolLit.
	VisitBoolLit(ctx *BoolLitContext) interface{}

	// Visit a parse tree produced by NimaParser#tipo.
	VisitTipo(ctx *TipoContext) interface{}

	// Visit a parse tree produced by NimaParser#block.
	VisitBlock(ctx *BlockContext) interface{}

	// Visit a parse tree produced by NimaParser#shapeBody.
	VisitShapeBody(ctx *ShapeBodyContext) interface{}

	// Visit a parse tree produced by NimaParser#Variavel.
	VisitVariavel(ctx *VariavelContext) interface{}

	// Visit a parse tree produced by NimaParser#Parenteses.
	VisitParenteses(ctx *ParentesesContext) interface{}

	// Visit a parse tree produced by NimaParser#Funcao.
	VisitFuncao(ctx *FuncaoContext) interface{}

	// Visit a parse tree produced by NimaParser#OuLogico.
	VisitOuLogico(ctx *OuLogicoContext) interface{}

	// Visit a parse tree produced by NimaParser#Comparacao.
	VisitComparacao(ctx *ComparacaoContext) interface{}

	// Visit a parse tree produced by NimaParser#Booleano.
	VisitBooleano(ctx *BooleanoContext) interface{}

	// Visit a parse tree produced by NimaParser#SomaSub.
	VisitSomaSub(ctx *SomaSubContext) interface{}

	// Visit a parse tree produced by NimaParser#Texto.
	VisitTexto(ctx *TextoContext) interface{}

	// Visit a parse tree produced by NimaParser#MultDiv.
	VisitMultDiv(ctx *MultDivContext) interface{}

	// Visit a parse tree produced by NimaParser#Negacao.
	VisitNegacao(ctx *NegacaoContext) interface{}

	// Visit a parse tree produced by NimaParser#Real.
	VisitReal(ctx *RealContext) interface{}

	// Visit a parse tree produced by NimaParser#Pi.
	VisitPi(ctx *PiContext) interface{}

	// Visit a parse tree produced by NimaParser#Potencia.
	VisitPotencia(ctx *PotenciaContext) interface{}

	// Visit a parse tree produced by NimaParser#ELogico.
	VisitELogico(ctx *ELogicoContext) interface{}

	// Visit a parse tree produced by NimaParser#Negativo.
	VisitNegativo(ctx *NegativoContext) interface{}

	// Visit a parse tree produced by NimaParser#Inteiro.
	VisitInteiro(ctx *InteiroContext) interface{}
}
