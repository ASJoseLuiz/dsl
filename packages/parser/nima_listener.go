// Code generated from packages/Nima.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // Nima
import "github.com/antlr4-go/antlr/v4"

// NimaListener is a complete listener for a parse tree produced by NimaParser.
type NimaListener interface {
	antlr.ParseTreeListener

	// EnterPrograma is called when entering the programa production.
	EnterPrograma(c *ProgramaContext)

	// EnterDeclaracao is called when entering the Declaracao production.
	EnterDeclaracao(c *DeclaracaoContext)

	// EnterAtribuicao is called when entering the Atribuicao production.
	EnterAtribuicao(c *AtribuicaoContext)

	// EnterSeSenao is called when entering the SeSenao production.
	EnterSeSenao(c *SeSenaoContext)

	// EnterEnquanto is called when entering the Enquanto production.
	EnterEnquanto(c *EnquantoContext)

	// EnterParaIntervalo is called when entering the ParaIntervalo production.
	EnterParaIntervalo(c *ParaIntervaloContext)

	// EnterDeclaracaoShape is called when entering the DeclaracaoShape production.
	EnterDeclaracaoShape(c *DeclaracaoShapeContext)

	// EnterSpawn is called when entering the Spawn production.
	EnterSpawn(c *SpawnContext)

	// EnterConverge is called when entering the Converge production.
	EnterConverge(c *ConvergeContext)

	// EnterColor is called when entering the Color production.
	EnterColor(c *ColorContext)

	// EnterBounce is called when entering the Bounce production.
	EnterBounce(c *BounceContext)

	// EnterMaxVelocity is called when entering the MaxVelocity production.
	EnterMaxVelocity(c *MaxVelocityContext)

	// EnterWait is called when entering the Wait production.
	EnterWait(c *WaitContext)

	// EnterSpawnOption is called when entering the spawnOption production.
	EnterSpawnOption(c *SpawnOptionContext)

	// EnterCor is called when entering the cor production.
	EnterCor(c *CorContext)

	// EnterBoolLit is called when entering the boolLit production.
	EnterBoolLit(c *BoolLitContext)

	// EnterTipo is called when entering the tipo production.
	EnterTipo(c *TipoContext)

	// EnterBlock is called when entering the block production.
	EnterBlock(c *BlockContext)

	// EnterShapeBody is called when entering the shapeBody production.
	EnterShapeBody(c *ShapeBodyContext)

	// EnterVariavel is called when entering the Variavel production.
	EnterVariavel(c *VariavelContext)

	// EnterParenteses is called when entering the Parenteses production.
	EnterParenteses(c *ParentesesContext)

	// EnterFuncao is called when entering the Funcao production.
	EnterFuncao(c *FuncaoContext)

	// EnterOuLogico is called when entering the OuLogico production.
	EnterOuLogico(c *OuLogicoContext)

	// EnterComparacao is called when entering the Comparacao production.
	EnterComparacao(c *ComparacaoContext)

	// EnterBooleano is called when entering the Booleano production.
	EnterBooleano(c *BooleanoContext)

	// EnterSomaSub is called when entering the SomaSub production.
	EnterSomaSub(c *SomaSubContext)

	// EnterTexto is called when entering the Texto production.
	EnterTexto(c *TextoContext)

	// EnterMultDiv is called when entering the MultDiv production.
	EnterMultDiv(c *MultDivContext)

	// EnterNegacao is called when entering the Negacao production.
	EnterNegacao(c *NegacaoContext)

	// EnterReal is called when entering the Real production.
	EnterReal(c *RealContext)

	// EnterPi is called when entering the Pi production.
	EnterPi(c *PiContext)

	// EnterPotencia is called when entering the Potencia production.
	EnterPotencia(c *PotenciaContext)

	// EnterELogico is called when entering the ELogico production.
	EnterELogico(c *ELogicoContext)

	// EnterNegativo is called when entering the Negativo production.
	EnterNegativo(c *NegativoContext)

	// EnterInteiro is called when entering the Inteiro production.
	EnterInteiro(c *InteiroContext)

	// ExitPrograma is called when exiting the programa production.
	ExitPrograma(c *ProgramaContext)

	// ExitDeclaracao is called when exiting the Declaracao production.
	ExitDeclaracao(c *DeclaracaoContext)

	// ExitAtribuicao is called when exiting the Atribuicao production.
	ExitAtribuicao(c *AtribuicaoContext)

	// ExitSeSenao is called when exiting the SeSenao production.
	ExitSeSenao(c *SeSenaoContext)

	// ExitEnquanto is called when exiting the Enquanto production.
	ExitEnquanto(c *EnquantoContext)

	// ExitParaIntervalo is called when exiting the ParaIntervalo production.
	ExitParaIntervalo(c *ParaIntervaloContext)

	// ExitDeclaracaoShape is called when exiting the DeclaracaoShape production.
	ExitDeclaracaoShape(c *DeclaracaoShapeContext)

	// ExitSpawn is called when exiting the Spawn production.
	ExitSpawn(c *SpawnContext)

	// ExitConverge is called when exiting the Converge production.
	ExitConverge(c *ConvergeContext)

	// ExitColor is called when exiting the Color production.
	ExitColor(c *ColorContext)

	// ExitBounce is called when exiting the Bounce production.
	ExitBounce(c *BounceContext)

	// ExitMaxVelocity is called when exiting the MaxVelocity production.
	ExitMaxVelocity(c *MaxVelocityContext)

	// ExitWait is called when exiting the Wait production.
	ExitWait(c *WaitContext)

	// ExitSpawnOption is called when exiting the spawnOption production.
	ExitSpawnOption(c *SpawnOptionContext)

	// ExitCor is called when exiting the cor production.
	ExitCor(c *CorContext)

	// ExitBoolLit is called when exiting the boolLit production.
	ExitBoolLit(c *BoolLitContext)

	// ExitTipo is called when exiting the tipo production.
	ExitTipo(c *TipoContext)

	// ExitBlock is called when exiting the block production.
	ExitBlock(c *BlockContext)

	// ExitShapeBody is called when exiting the shapeBody production.
	ExitShapeBody(c *ShapeBodyContext)

	// ExitVariavel is called when exiting the Variavel production.
	ExitVariavel(c *VariavelContext)

	// ExitParenteses is called when exiting the Parenteses production.
	ExitParenteses(c *ParentesesContext)

	// ExitFuncao is called when exiting the Funcao production.
	ExitFuncao(c *FuncaoContext)

	// ExitOuLogico is called when exiting the OuLogico production.
	ExitOuLogico(c *OuLogicoContext)

	// ExitComparacao is called when exiting the Comparacao production.
	ExitComparacao(c *ComparacaoContext)

	// ExitBooleano is called when exiting the Booleano production.
	ExitBooleano(c *BooleanoContext)

	// ExitSomaSub is called when exiting the SomaSub production.
	ExitSomaSub(c *SomaSubContext)

	// ExitTexto is called when exiting the Texto production.
	ExitTexto(c *TextoContext)

	// ExitMultDiv is called when exiting the MultDiv production.
	ExitMultDiv(c *MultDivContext)

	// ExitNegacao is called when exiting the Negacao production.
	ExitNegacao(c *NegacaoContext)

	// ExitReal is called when exiting the Real production.
	ExitReal(c *RealContext)

	// ExitPi is called when exiting the Pi production.
	ExitPi(c *PiContext)

	// ExitPotencia is called when exiting the Potencia production.
	ExitPotencia(c *PotenciaContext)

	// ExitELogico is called when exiting the ELogico production.
	ExitELogico(c *ELogicoContext)

	// ExitNegativo is called when exiting the Negativo production.
	ExitNegativo(c *NegativoContext)

	// ExitInteiro is called when exiting the Inteiro production.
	ExitInteiro(c *InteiroContext)
}
