package main

import (
	"fmt"
	"log"
	"os"
	"simlamb/engine"
	"simlamb/packages/parser"
	"simlamb/packages/semantic"
	"simlamb/web"

	"github.com/antlr4-go/antlr/v4"
)

type syntaxErrorListener struct {
	*antlr.DefaultErrorListener
	Errors []string
}

func (l *syntaxErrorListener) SyntaxError(
	recognizer antlr.Recognizer, offendingSymbol interface{},
	line, column int, msg string, e antlr.RecognitionException,
) {
	l.Errors = append(l.Errors, fmt.Sprintf("[linha %d:%d] %s", line, column, msg))
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("uso: nima <arquivo.nima>")
		os.Exit(1)
	}

	conteudo, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("erro ao ler arquivo:", err)
		os.Exit(1)
	}

	input := antlr.NewInputStream(string(conteudo))
	lexer := parser.NewNimaLexer(input)

	lexErrListener := &syntaxErrorListener{}
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(lexErrListener)

	tokens := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	p := parser.NewNimaParser(tokens)

	parseErrListener := &syntaxErrorListener{}
	p.RemoveErrorListeners()
	p.AddErrorListener(parseErrListener)

	tree := p.Programa()

	if len(lexErrListener.Errors) > 0 {
		fmt.Println("=== Erros léxicos ===")
		for _, e := range lexErrListener.Errors {
			fmt.Println(e)
		}
		os.Exit(1)
	}

	if len(parseErrListener.Errors) > 0 {
		fmt.Println("=== Erros sintáticos ===")
		for _, e := range parseErrListener.Errors {
			fmt.Println(e)
		}
		os.Exit(1)
	}

	analyzer := semantic.NewAnalyzer()
	analyzer.Visit(tree)

	if len(analyzer.Errors) > 0 {
		fmt.Println("=== Erros semânticos ===")
		for _, e := range analyzer.Errors {
			fmt.Println(e.String())
		}
		os.Exit(1)
	}

	fmt.Println("✓ Programa válido.")

	eng := engine.New(engine.DefaultConfig())
	interp := engine.NewInterpreter(eng)

	serverErr := make(chan error, 1)
	go func() { serverErr <- web.Serve(":9090", eng) }()

	fmt.Println("Servindo em http://localhost:9090 — abra o navegador para acompanhar a animação.")
	go interp.Visit(tree)

	log.Fatal(<-serverErr)
}
