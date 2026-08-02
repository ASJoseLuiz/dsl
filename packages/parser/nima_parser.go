// Code generated from packages/Nima.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // Nima
import (
	"fmt"
	"strconv"
	"sync"

	"github.com/antlr4-go/antlr/v4"
)

// Suppress unused import errors
var _ = fmt.Printf
var _ = strconv.Itoa
var _ = sync.Once{}

type NimaParser struct {
	*antlr.BaseParser
}

var NimaParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func nimaParserInit() {
	staticData := &NimaParserStaticData
	staticData.LiteralNames = []string{
		"", "'let'", "'='", "';'", "'if'", "'else'", "'while'", "'for'", "'from'",
		"'to'", "'step'", "'shape'", "'('", "')'", "'spawn'", "'converge'",
		"'strength'", "'color'", "'bounce'", "'maxVelocity'", "'wait'", "'radius'",
		"'velocity'", "'acceleration'", "'red'", "'blue'", "'purple'", "'white'",
		"'green'", "'yellow'", "'orange'", "'black'", "'cyan'", "'magenta'",
		"'pink'", "'gray'", "'true'", "'false'", "'int'", "'float'", "'string'",
		"'{'", "'}'", "'-'", "'sin'", "'cos'", "'sqrt'", "'abs'", "'pow'", "','",
		"'*'", "'/'", "'+'", "'<'", "'>'", "'=='", "'!='", "'>='", "'<='", "'not'",
		"'and'", "'or'", "'pi'",
	}
	staticData.SymbolicNames = []string{
		"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "",
		"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "",
		"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "",
		"", "", "", "", "", "", "", "", "", "", "", "", "WS", "COMMENT", "INT",
		"FLOAT", "STRING", "ID",
	}
	staticData.RuleNames = []string{
		"programa", "instrucao", "spawnOption", "cor", "boolLit", "tipo", "block",
		"shapeBody", "expr",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 1, 68, 209, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2, 4, 7,
		4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 1, 0, 5, 0, 20, 8, 0,
		10, 0, 12, 0, 23, 9, 0, 1, 0, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 3, 1,
		44, 8, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 1, 3, 1, 58, 8, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 5, 1, 73, 8, 1, 10, 1, 12, 1, 76, 9, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 3, 1, 87, 8, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 3, 1, 115, 8, 1, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2,
		1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 2, 3, 2, 132, 8, 2, 1, 3, 1, 3,
		1, 4, 1, 4, 1, 5, 1, 5, 1, 6, 1, 6, 5, 6, 142, 8, 6, 10, 6, 12, 6, 145,
		9, 6, 1, 6, 1, 6, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7,
		1, 7, 1, 7, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8,
		1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8,
		1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 3, 8, 187, 8, 8, 1, 8, 1, 8, 1, 8, 1, 8,
		1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 5, 8,
		204, 8, 8, 10, 8, 12, 8, 207, 9, 8, 1, 8, 0, 1, 16, 9, 0, 2, 4, 6, 8, 10,
		12, 14, 16, 0, 7, 1, 0, 24, 35, 1, 0, 36, 37, 1, 0, 38, 40, 1, 0, 44, 47,
		1, 0, 50, 51, 2, 0, 43, 43, 52, 52, 1, 0, 53, 58, 233, 0, 21, 1, 0, 0,
		0, 2, 114, 1, 0, 0, 0, 4, 131, 1, 0, 0, 0, 6, 133, 1, 0, 0, 0, 8, 135,
		1, 0, 0, 0, 10, 137, 1, 0, 0, 0, 12, 139, 1, 0, 0, 0, 14, 148, 1, 0, 0,
		0, 16, 186, 1, 0, 0, 0, 18, 20, 3, 2, 1, 0, 19, 18, 1, 0, 0, 0, 20, 23,
		1, 0, 0, 0, 21, 19, 1, 0, 0, 0, 21, 22, 1, 0, 0, 0, 22, 24, 1, 0, 0, 0,
		23, 21, 1, 0, 0, 0, 24, 25, 5, 0, 0, 1, 25, 1, 1, 0, 0, 0, 26, 27, 5, 1,
		0, 0, 27, 28, 3, 10, 5, 0, 28, 29, 5, 68, 0, 0, 29, 30, 5, 2, 0, 0, 30,
		31, 3, 16, 8, 0, 31, 32, 5, 3, 0, 0, 32, 115, 1, 0, 0, 0, 33, 34, 5, 68,
		0, 0, 34, 35, 5, 2, 0, 0, 35, 36, 3, 16, 8, 0, 36, 37, 5, 3, 0, 0, 37,
		115, 1, 0, 0, 0, 38, 39, 5, 4, 0, 0, 39, 40, 3, 16, 8, 0, 40, 43, 3, 12,
		6, 0, 41, 42, 5, 5, 0, 0, 42, 44, 3, 12, 6, 0, 43, 41, 1, 0, 0, 0, 43,
		44, 1, 0, 0, 0, 44, 115, 1, 0, 0, 0, 45, 46, 5, 6, 0, 0, 46, 47, 3, 16,
		8, 0, 47, 48, 3, 12, 6, 0, 48, 115, 1, 0, 0, 0, 49, 50, 5, 7, 0, 0, 50,
		51, 5, 68, 0, 0, 51, 52, 5, 8, 0, 0, 52, 53, 3, 16, 8, 0, 53, 54, 5, 9,
		0, 0, 54, 57, 3, 16, 8, 0, 55, 56, 5, 10, 0, 0, 56, 58, 3, 16, 8, 0, 57,
		55, 1, 0, 0, 0, 57, 58, 1, 0, 0, 0, 58, 59, 1, 0, 0, 0, 59, 60, 3, 12,
		6, 0, 60, 115, 1, 0, 0, 0, 61, 62, 5, 11, 0, 0, 62, 63, 5, 68, 0, 0, 63,
		64, 5, 12, 0, 0, 64, 65, 5, 68, 0, 0, 65, 66, 5, 13, 0, 0, 66, 115, 3,
		14, 7, 0, 67, 68, 5, 14, 0, 0, 68, 69, 5, 12, 0, 0, 69, 70, 3, 16, 8, 0,
		70, 74, 5, 13, 0, 0, 71, 73, 3, 4, 2, 0, 72, 71, 1, 0, 0, 0, 73, 76, 1,
		0, 0, 0, 74, 72, 1, 0, 0, 0, 74, 75, 1, 0, 0, 0, 75, 77, 1, 0, 0, 0, 76,
		74, 1, 0, 0, 0, 77, 78, 5, 3, 0, 0, 78, 115, 1, 0, 0, 0, 79, 80, 5, 15,
		0, 0, 80, 86, 5, 68, 0, 0, 81, 82, 5, 8, 0, 0, 82, 83, 3, 16, 8, 0, 83,
		84, 5, 9, 0, 0, 84, 85, 3, 16, 8, 0, 85, 87, 1, 0, 0, 0, 86, 81, 1, 0,
		0, 0, 86, 87, 1, 0, 0, 0, 87, 88, 1, 0, 0, 0, 88, 89, 5, 16, 0, 0, 89,
		90, 5, 12, 0, 0, 90, 91, 3, 16, 8, 0, 91, 92, 5, 13, 0, 0, 92, 93, 5, 3,
		0, 0, 93, 115, 1, 0, 0, 0, 94, 95, 5, 17, 0, 0, 95, 96, 3, 6, 3, 0, 96,
		97, 5, 3, 0, 0, 97, 115, 1, 0, 0, 0, 98, 99, 5, 18, 0, 0, 99, 100, 3, 8,
		4, 0, 100, 101, 5, 3, 0, 0, 101, 115, 1, 0, 0, 0, 102, 103, 5, 19, 0, 0,
		103, 104, 5, 12, 0, 0, 104, 105, 3, 16, 8, 0, 105, 106, 5, 13, 0, 0, 106,
		107, 5, 3, 0, 0, 107, 115, 1, 0, 0, 0, 108, 109, 5, 20, 0, 0, 109, 110,
		5, 12, 0, 0, 110, 111, 3, 16, 8, 0, 111, 112, 5, 13, 0, 0, 112, 113, 5,
		3, 0, 0, 113, 115, 1, 0, 0, 0, 114, 26, 1, 0, 0, 0, 114, 33, 1, 0, 0, 0,
		114, 38, 1, 0, 0, 0, 114, 45, 1, 0, 0, 0, 114, 49, 1, 0, 0, 0, 114, 61,
		1, 0, 0, 0, 114, 67, 1, 0, 0, 0, 114, 79, 1, 0, 0, 0, 114, 94, 1, 0, 0,
		0, 114, 98, 1, 0, 0, 0, 114, 102, 1, 0, 0, 0, 114, 108, 1, 0, 0, 0, 115,
		3, 1, 0, 0, 0, 116, 117, 5, 21, 0, 0, 117, 118, 5, 12, 0, 0, 118, 119,
		3, 16, 8, 0, 119, 120, 5, 13, 0, 0, 120, 132, 1, 0, 0, 0, 121, 122, 5,
		22, 0, 0, 122, 123, 5, 12, 0, 0, 123, 124, 3, 16, 8, 0, 124, 125, 5, 13,
		0, 0, 125, 132, 1, 0, 0, 0, 126, 127, 5, 23, 0, 0, 127, 128, 5, 12, 0,
		0, 128, 129, 3, 16, 8, 0, 129, 130, 5, 13, 0, 0, 130, 132, 1, 0, 0, 0,
		131, 116, 1, 0, 0, 0, 131, 121, 1, 0, 0, 0, 131, 126, 1, 0, 0, 0, 132,
		5, 1, 0, 0, 0, 133, 134, 7, 0, 0, 0, 134, 7, 1, 0, 0, 0, 135, 136, 7, 1,
		0, 0, 136, 9, 1, 0, 0, 0, 137, 138, 7, 2, 0, 0, 138, 11, 1, 0, 0, 0, 139,
		143, 5, 41, 0, 0, 140, 142, 3, 2, 1, 0, 141, 140, 1, 0, 0, 0, 142, 145,
		1, 0, 0, 0, 143, 141, 1, 0, 0, 0, 143, 144, 1, 0, 0, 0, 144, 146, 1, 0,
		0, 0, 145, 143, 1, 0, 0, 0, 146, 147, 5, 42, 0, 0, 147, 13, 1, 0, 0, 0,
		148, 149, 5, 41, 0, 0, 149, 150, 5, 68, 0, 0, 150, 151, 5, 2, 0, 0, 151,
		152, 3, 16, 8, 0, 152, 153, 5, 3, 0, 0, 153, 154, 5, 68, 0, 0, 154, 155,
		5, 2, 0, 0, 155, 156, 3, 16, 8, 0, 156, 157, 5, 3, 0, 0, 157, 158, 5, 42,
		0, 0, 158, 15, 1, 0, 0, 0, 159, 160, 6, 8, -1, 0, 160, 161, 5, 12, 0, 0,
		161, 162, 3, 16, 8, 0, 162, 163, 5, 13, 0, 0, 163, 187, 1, 0, 0, 0, 164,
		165, 5, 43, 0, 0, 165, 187, 3, 16, 8, 15, 166, 167, 7, 3, 0, 0, 167, 168,
		5, 12, 0, 0, 168, 169, 3, 16, 8, 0, 169, 170, 5, 13, 0, 0, 170, 187, 1,
		0, 0, 0, 171, 172, 5, 48, 0, 0, 172, 173, 5, 12, 0, 0, 173, 174, 3, 16,
		8, 0, 174, 175, 5, 49, 0, 0, 175, 176, 3, 16, 8, 0, 176, 177, 5, 13, 0,
		0, 177, 187, 1, 0, 0, 0, 178, 179, 5, 59, 0, 0, 179, 187, 3, 16, 8, 9,
		180, 187, 5, 62, 0, 0, 181, 187, 5, 65, 0, 0, 182, 187, 5, 66, 0, 0, 183,
		187, 5, 67, 0, 0, 184, 187, 7, 1, 0, 0, 185, 187, 5, 68, 0, 0, 186, 159,
		1, 0, 0, 0, 186, 164, 1, 0, 0, 0, 186, 166, 1, 0, 0, 0, 186, 171, 1, 0,
		0, 0, 186, 178, 1, 0, 0, 0, 186, 180, 1, 0, 0, 0, 186, 181, 1, 0, 0, 0,
		186, 182, 1, 0, 0, 0, 186, 183, 1, 0, 0, 0, 186, 184, 1, 0, 0, 0, 186,
		185, 1, 0, 0, 0, 187, 205, 1, 0, 0, 0, 188, 189, 10, 12, 0, 0, 189, 190,
		7, 4, 0, 0, 190, 204, 3, 16, 8, 13, 191, 192, 10, 11, 0, 0, 192, 193, 7,
		5, 0, 0, 193, 204, 3, 16, 8, 12, 194, 195, 10, 10, 0, 0, 195, 196, 7, 6,
		0, 0, 196, 204, 3, 16, 8, 11, 197, 198, 10, 8, 0, 0, 198, 199, 5, 60, 0,
		0, 199, 204, 3, 16, 8, 9, 200, 201, 10, 7, 0, 0, 201, 202, 5, 61, 0, 0,
		202, 204, 3, 16, 8, 8, 203, 188, 1, 0, 0, 0, 203, 191, 1, 0, 0, 0, 203,
		194, 1, 0, 0, 0, 203, 197, 1, 0, 0, 0, 203, 200, 1, 0, 0, 0, 204, 207,
		1, 0, 0, 0, 205, 203, 1, 0, 0, 0, 205, 206, 1, 0, 0, 0, 206, 17, 1, 0,
		0, 0, 207, 205, 1, 0, 0, 0, 11, 21, 43, 57, 74, 86, 114, 131, 143, 186,
		203, 205,
	}
	deserializer := antlr.NewATNDeserializer(nil)
	staticData.atn = deserializer.Deserialize(staticData.serializedATN)
	atn := staticData.atn
	staticData.decisionToDFA = make([]*antlr.DFA, len(atn.DecisionToState))
	decisionToDFA := staticData.decisionToDFA
	for index, state := range atn.DecisionToState {
		decisionToDFA[index] = antlr.NewDFA(state, index)
	}
}

// NimaParserInit initializes any static state used to implement NimaParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewNimaParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func NimaParserInit() {
	staticData := &NimaParserStaticData
	staticData.once.Do(nimaParserInit)
}

// NewNimaParser produces a new parser instance for the optional input antlr.TokenStream.
func NewNimaParser(input antlr.TokenStream) *NimaParser {
	NimaParserInit()
	this := new(NimaParser)
	this.BaseParser = antlr.NewBaseParser(input)
	staticData := &NimaParserStaticData
	this.Interpreter = antlr.NewParserATNSimulator(this, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	this.RuleNames = staticData.RuleNames
	this.LiteralNames = staticData.LiteralNames
	this.SymbolicNames = staticData.SymbolicNames
	this.GrammarFileName = "Nima.g4"

	return this
}

// NimaParser tokens.
const (
	NimaParserEOF     = antlr.TokenEOF
	NimaParserT__0    = 1
	NimaParserT__1    = 2
	NimaParserT__2    = 3
	NimaParserT__3    = 4
	NimaParserT__4    = 5
	NimaParserT__5    = 6
	NimaParserT__6    = 7
	NimaParserT__7    = 8
	NimaParserT__8    = 9
	NimaParserT__9    = 10
	NimaParserT__10   = 11
	NimaParserT__11   = 12
	NimaParserT__12   = 13
	NimaParserT__13   = 14
	NimaParserT__14   = 15
	NimaParserT__15   = 16
	NimaParserT__16   = 17
	NimaParserT__17   = 18
	NimaParserT__18   = 19
	NimaParserT__19   = 20
	NimaParserT__20   = 21
	NimaParserT__21   = 22
	NimaParserT__22   = 23
	NimaParserT__23   = 24
	NimaParserT__24   = 25
	NimaParserT__25   = 26
	NimaParserT__26   = 27
	NimaParserT__27   = 28
	NimaParserT__28   = 29
	NimaParserT__29   = 30
	NimaParserT__30   = 31
	NimaParserT__31   = 32
	NimaParserT__32   = 33
	NimaParserT__33   = 34
	NimaParserT__34   = 35
	NimaParserT__35   = 36
	NimaParserT__36   = 37
	NimaParserT__37   = 38
	NimaParserT__38   = 39
	NimaParserT__39   = 40
	NimaParserT__40   = 41
	NimaParserT__41   = 42
	NimaParserT__42   = 43
	NimaParserT__43   = 44
	NimaParserT__44   = 45
	NimaParserT__45   = 46
	NimaParserT__46   = 47
	NimaParserT__47   = 48
	NimaParserT__48   = 49
	NimaParserT__49   = 50
	NimaParserT__50   = 51
	NimaParserT__51   = 52
	NimaParserT__52   = 53
	NimaParserT__53   = 54
	NimaParserT__54   = 55
	NimaParserT__55   = 56
	NimaParserT__56   = 57
	NimaParserT__57   = 58
	NimaParserT__58   = 59
	NimaParserT__59   = 60
	NimaParserT__60   = 61
	NimaParserT__61   = 62
	NimaParserWS      = 63
	NimaParserCOMMENT = 64
	NimaParserINT     = 65
	NimaParserFLOAT   = 66
	NimaParserSTRING  = 67
	NimaParserID      = 68
)

// NimaParser rules.
const (
	NimaParserRULE_programa    = 0
	NimaParserRULE_instrucao   = 1
	NimaParserRULE_spawnOption = 2
	NimaParserRULE_cor         = 3
	NimaParserRULE_boolLit     = 4
	NimaParserRULE_tipo        = 5
	NimaParserRULE_block       = 6
	NimaParserRULE_shapeBody   = 7
	NimaParserRULE_expr        = 8
)

// IProgramaContext is an interface to support dynamic dispatch.
type IProgramaContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	EOF() antlr.TerminalNode
	AllInstrucao() []IInstrucaoContext
	Instrucao(i int) IInstrucaoContext

	// IsProgramaContext differentiates from other interfaces.
	IsProgramaContext()
}

type ProgramaContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyProgramaContext() *ProgramaContext {
	var p = new(ProgramaContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_programa
	return p
}

func InitEmptyProgramaContext(p *ProgramaContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_programa
}

func (*ProgramaContext) IsProgramaContext() {}

func NewProgramaContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ProgramaContext {
	var p = new(ProgramaContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = NimaParserRULE_programa

	return p
}

func (s *ProgramaContext) GetParser() antlr.Parser { return s.parser }

func (s *ProgramaContext) EOF() antlr.TerminalNode {
	return s.GetToken(NimaParserEOF, 0)
}

func (s *ProgramaContext) AllInstrucao() []IInstrucaoContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IInstrucaoContext); ok {
			len++
		}
	}

	tst := make([]IInstrucaoContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IInstrucaoContext); ok {
			tst[i] = t.(IInstrucaoContext)
			i++
		}
	}

	return tst
}

func (s *ProgramaContext) Instrucao(i int) IInstrucaoContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IInstrucaoContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IInstrucaoContext)
}

func (s *ProgramaContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ProgramaContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ProgramaContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterPrograma(s)
	}
}

func (s *ProgramaContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitPrograma(s)
	}
}

func (s *ProgramaContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitPrograma(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *NimaParser) Programa() (localctx IProgramaContext) {
	localctx = NewProgramaContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 0, NimaParserRULE_programa)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(21)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for ((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&2017490) != 0) || _la == NimaParserID {
		{
			p.SetState(18)
			p.Instrucao()
		}

		p.SetState(23)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(24)
		p.Match(NimaParserEOF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IInstrucaoContext is an interface to support dynamic dispatch.
type IInstrucaoContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsInstrucaoContext differentiates from other interfaces.
	IsInstrucaoContext()
}

type InstrucaoContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyInstrucaoContext() *InstrucaoContext {
	var p = new(InstrucaoContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_instrucao
	return p
}

func InitEmptyInstrucaoContext(p *InstrucaoContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_instrucao
}

func (*InstrucaoContext) IsInstrucaoContext() {}

func NewInstrucaoContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *InstrucaoContext {
	var p = new(InstrucaoContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = NimaParserRULE_instrucao

	return p
}

func (s *InstrucaoContext) GetParser() antlr.Parser { return s.parser }

func (s *InstrucaoContext) CopyAll(ctx *InstrucaoContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *InstrucaoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *InstrucaoContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type ParaIntervaloContext struct {
	InstrucaoContext
}

func NewParaIntervaloContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ParaIntervaloContext {
	var p = new(ParaIntervaloContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *ParaIntervaloContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ParaIntervaloContext) ID() antlr.TerminalNode {
	return s.GetToken(NimaParserID, 0)
}

func (s *ParaIntervaloContext) AllExpr() []IExprContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExprContext); ok {
			len++
		}
	}

	tst := make([]IExprContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExprContext); ok {
			tst[i] = t.(IExprContext)
			i++
		}
	}

	return tst
}

func (s *ParaIntervaloContext) Expr(i int) IExprContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *ParaIntervaloContext) Block() IBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBlockContext)
}

func (s *ParaIntervaloContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterParaIntervalo(s)
	}
}

func (s *ParaIntervaloContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitParaIntervalo(s)
	}
}

func (s *ParaIntervaloContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitParaIntervalo(s)

	default:
		return t.VisitChildren(s)
	}
}

type MaxVelocityContext struct {
	InstrucaoContext
}

func NewMaxVelocityContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *MaxVelocityContext {
	var p = new(MaxVelocityContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *MaxVelocityContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *MaxVelocityContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *MaxVelocityContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterMaxVelocity(s)
	}
}

func (s *MaxVelocityContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitMaxVelocity(s)
	}
}

func (s *MaxVelocityContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitMaxVelocity(s)

	default:
		return t.VisitChildren(s)
	}
}

type EnquantoContext struct {
	InstrucaoContext
}

func NewEnquantoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *EnquantoContext {
	var p = new(EnquantoContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *EnquantoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *EnquantoContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *EnquantoContext) Block() IBlockContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBlockContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBlockContext)
}

func (s *EnquantoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterEnquanto(s)
	}
}

func (s *EnquantoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitEnquanto(s)
	}
}

func (s *EnquantoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitEnquanto(s)

	default:
		return t.VisitChildren(s)
	}
}

type SeSenaoContext struct {
	InstrucaoContext
}

func NewSeSenaoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SeSenaoContext {
	var p = new(SeSenaoContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *SeSenaoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SeSenaoContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *SeSenaoContext) AllBlock() []IBlockContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IBlockContext); ok {
			len++
		}
	}

	tst := make([]IBlockContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IBlockContext); ok {
			tst[i] = t.(IBlockContext)
			i++
		}
	}

	return tst
}

func (s *SeSenaoContext) Block(i int) IBlockContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBlockContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBlockContext)
}

func (s *SeSenaoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterSeSenao(s)
	}
}

func (s *SeSenaoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitSeSenao(s)
	}
}

func (s *SeSenaoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitSeSenao(s)

	default:
		return t.VisitChildren(s)
	}
}

type ColorContext struct {
	InstrucaoContext
}

func NewColorContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ColorContext {
	var p = new(ColorContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *ColorContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ColorContext) Cor() ICorContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICorContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICorContext)
}

func (s *ColorContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterColor(s)
	}
}

func (s *ColorContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitColor(s)
	}
}

func (s *ColorContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitColor(s)

	default:
		return t.VisitChildren(s)
	}
}

type DeclaracaoContext struct {
	InstrucaoContext
}

func NewDeclaracaoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DeclaracaoContext {
	var p = new(DeclaracaoContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *DeclaracaoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeclaracaoContext) Tipo() ITipoContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITipoContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITipoContext)
}

func (s *DeclaracaoContext) ID() antlr.TerminalNode {
	return s.GetToken(NimaParserID, 0)
}

func (s *DeclaracaoContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *DeclaracaoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterDeclaracao(s)
	}
}

func (s *DeclaracaoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitDeclaracao(s)
	}
}

func (s *DeclaracaoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitDeclaracao(s)

	default:
		return t.VisitChildren(s)
	}
}

type ConvergeContext struct {
	InstrucaoContext
}

func NewConvergeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ConvergeContext {
	var p = new(ConvergeContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *ConvergeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ConvergeContext) ID() antlr.TerminalNode {
	return s.GetToken(NimaParserID, 0)
}

func (s *ConvergeContext) AllExpr() []IExprContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExprContext); ok {
			len++
		}
	}

	tst := make([]IExprContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExprContext); ok {
			tst[i] = t.(IExprContext)
			i++
		}
	}

	return tst
}

func (s *ConvergeContext) Expr(i int) IExprContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *ConvergeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterConverge(s)
	}
}

func (s *ConvergeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitConverge(s)
	}
}

func (s *ConvergeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitConverge(s)

	default:
		return t.VisitChildren(s)
	}
}

type BounceContext struct {
	InstrucaoContext
}

func NewBounceContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *BounceContext {
	var p = new(BounceContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *BounceContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BounceContext) BoolLit() IBoolLitContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBoolLitContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBoolLitContext)
}

func (s *BounceContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterBounce(s)
	}
}

func (s *BounceContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitBounce(s)
	}
}

func (s *BounceContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitBounce(s)

	default:
		return t.VisitChildren(s)
	}
}

type DeclaracaoShapeContext struct {
	InstrucaoContext
}

func NewDeclaracaoShapeContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DeclaracaoShapeContext {
	var p = new(DeclaracaoShapeContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *DeclaracaoShapeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DeclaracaoShapeContext) AllID() []antlr.TerminalNode {
	return s.GetTokens(NimaParserID)
}

func (s *DeclaracaoShapeContext) ID(i int) antlr.TerminalNode {
	return s.GetToken(NimaParserID, i)
}

func (s *DeclaracaoShapeContext) ShapeBody() IShapeBodyContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IShapeBodyContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IShapeBodyContext)
}

func (s *DeclaracaoShapeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterDeclaracaoShape(s)
	}
}

func (s *DeclaracaoShapeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitDeclaracaoShape(s)
	}
}

func (s *DeclaracaoShapeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitDeclaracaoShape(s)

	default:
		return t.VisitChildren(s)
	}
}

type AtribuicaoContext struct {
	InstrucaoContext
}

func NewAtribuicaoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AtribuicaoContext {
	var p = new(AtribuicaoContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *AtribuicaoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AtribuicaoContext) ID() antlr.TerminalNode {
	return s.GetToken(NimaParserID, 0)
}

func (s *AtribuicaoContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *AtribuicaoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterAtribuicao(s)
	}
}

func (s *AtribuicaoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitAtribuicao(s)
	}
}

func (s *AtribuicaoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitAtribuicao(s)

	default:
		return t.VisitChildren(s)
	}
}

type WaitContext struct {
	InstrucaoContext
}

func NewWaitContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *WaitContext {
	var p = new(WaitContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *WaitContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *WaitContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *WaitContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterWait(s)
	}
}

func (s *WaitContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitWait(s)
	}
}

func (s *WaitContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitWait(s)

	default:
		return t.VisitChildren(s)
	}
}

type SpawnContext struct {
	InstrucaoContext
}

func NewSpawnContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SpawnContext {
	var p = new(SpawnContext)

	InitEmptyInstrucaoContext(&p.InstrucaoContext)
	p.parser = parser
	p.CopyAll(ctx.(*InstrucaoContext))

	return p
}

func (s *SpawnContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SpawnContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *SpawnContext) AllSpawnOption() []ISpawnOptionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(ISpawnOptionContext); ok {
			len++
		}
	}

	tst := make([]ISpawnOptionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(ISpawnOptionContext); ok {
			tst[i] = t.(ISpawnOptionContext)
			i++
		}
	}

	return tst
}

func (s *SpawnContext) SpawnOption(i int) ISpawnOptionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISpawnOptionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISpawnOptionContext)
}

func (s *SpawnContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterSpawn(s)
	}
}

func (s *SpawnContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitSpawn(s)
	}
}

func (s *SpawnContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitSpawn(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *NimaParser) Instrucao() (localctx IInstrucaoContext) {
	localctx = NewInstrucaoContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 2, NimaParserRULE_instrucao)
	var _la int

	p.SetState(114)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case NimaParserT__0:
		localctx = NewDeclaracaoContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(26)
			p.Match(NimaParserT__0)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(27)
			p.Tipo()
		}
		{
			p.SetState(28)
			p.Match(NimaParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(29)
			p.Match(NimaParserT__1)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(30)
			p.expr(0)
		}
		{
			p.SetState(31)
			p.Match(NimaParserT__2)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserID:
		localctx = NewAtribuicaoContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(33)
			p.Match(NimaParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(34)
			p.Match(NimaParserT__1)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(35)
			p.expr(0)
		}
		{
			p.SetState(36)
			p.Match(NimaParserT__2)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__3:
		localctx = NewSeSenaoContext(p, localctx)
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(38)
			p.Match(NimaParserT__3)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(39)
			p.expr(0)
		}
		{
			p.SetState(40)
			p.Block()
		}
		p.SetState(43)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == NimaParserT__4 {
			{
				p.SetState(41)
				p.Match(NimaParserT__4)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(42)
				p.Block()
			}

		}

	case NimaParserT__5:
		localctx = NewEnquantoContext(p, localctx)
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(45)
			p.Match(NimaParserT__5)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(46)
			p.expr(0)
		}
		{
			p.SetState(47)
			p.Block()
		}

	case NimaParserT__6:
		localctx = NewParaIntervaloContext(p, localctx)
		p.EnterOuterAlt(localctx, 5)
		{
			p.SetState(49)
			p.Match(NimaParserT__6)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(50)
			p.Match(NimaParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(51)
			p.Match(NimaParserT__7)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(52)
			p.expr(0)
		}
		{
			p.SetState(53)
			p.Match(NimaParserT__8)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(54)
			p.expr(0)
		}
		p.SetState(57)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == NimaParserT__9 {
			{
				p.SetState(55)
				p.Match(NimaParserT__9)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(56)
				p.expr(0)
			}

		}
		{
			p.SetState(59)
			p.Block()
		}

	case NimaParserT__10:
		localctx = NewDeclaracaoShapeContext(p, localctx)
		p.EnterOuterAlt(localctx, 6)
		{
			p.SetState(61)
			p.Match(NimaParserT__10)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(62)
			p.Match(NimaParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(63)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(64)
			p.Match(NimaParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(65)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(66)
			p.ShapeBody()
		}

	case NimaParserT__13:
		localctx = NewSpawnContext(p, localctx)
		p.EnterOuterAlt(localctx, 7)
		{
			p.SetState(67)
			p.Match(NimaParserT__13)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(68)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(69)
			p.expr(0)
		}
		{
			p.SetState(70)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(74)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		for (int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&14680064) != 0 {
			{
				p.SetState(71)
				p.SpawnOption()
			}

			p.SetState(76)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)
		}
		{
			p.SetState(77)
			p.Match(NimaParserT__2)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__14:
		localctx = NewConvergeContext(p, localctx)
		p.EnterOuterAlt(localctx, 8)
		{
			p.SetState(79)
			p.Match(NimaParserT__14)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(80)
			p.Match(NimaParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(86)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == NimaParserT__7 {
			{
				p.SetState(81)
				p.Match(NimaParserT__7)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(82)
				p.expr(0)
			}
			{
				p.SetState(83)
				p.Match(NimaParserT__8)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(84)
				p.expr(0)
			}

		}
		{
			p.SetState(88)
			p.Match(NimaParserT__15)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(89)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(90)
			p.expr(0)
		}
		{
			p.SetState(91)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(92)
			p.Match(NimaParserT__2)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__16:
		localctx = NewColorContext(p, localctx)
		p.EnterOuterAlt(localctx, 9)
		{
			p.SetState(94)
			p.Match(NimaParserT__16)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(95)
			p.Cor()
		}
		{
			p.SetState(96)
			p.Match(NimaParserT__2)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__17:
		localctx = NewBounceContext(p, localctx)
		p.EnterOuterAlt(localctx, 10)
		{
			p.SetState(98)
			p.Match(NimaParserT__17)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(99)
			p.BoolLit()
		}
		{
			p.SetState(100)
			p.Match(NimaParserT__2)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__18:
		localctx = NewMaxVelocityContext(p, localctx)
		p.EnterOuterAlt(localctx, 11)
		{
			p.SetState(102)
			p.Match(NimaParserT__18)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(103)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(104)
			p.expr(0)
		}
		{
			p.SetState(105)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(106)
			p.Match(NimaParserT__2)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__19:
		localctx = NewWaitContext(p, localctx)
		p.EnterOuterAlt(localctx, 12)
		{
			p.SetState(108)
			p.Match(NimaParserT__19)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(109)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(110)
			p.expr(0)
		}
		{
			p.SetState(111)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(112)
			p.Match(NimaParserT__2)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ISpawnOptionContext is an interface to support dynamic dispatch.
type ISpawnOptionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	Expr() IExprContext

	// IsSpawnOptionContext differentiates from other interfaces.
	IsSpawnOptionContext()
}

type SpawnOptionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySpawnOptionContext() *SpawnOptionContext {
	var p = new(SpawnOptionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_spawnOption
	return p
}

func InitEmptySpawnOptionContext(p *SpawnOptionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_spawnOption
}

func (*SpawnOptionContext) IsSpawnOptionContext() {}

func NewSpawnOptionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SpawnOptionContext {
	var p = new(SpawnOptionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = NimaParserRULE_spawnOption

	return p
}

func (s *SpawnOptionContext) GetParser() antlr.Parser { return s.parser }

func (s *SpawnOptionContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *SpawnOptionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SpawnOptionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SpawnOptionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterSpawnOption(s)
	}
}

func (s *SpawnOptionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitSpawnOption(s)
	}
}

func (s *SpawnOptionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitSpawnOption(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *NimaParser) SpawnOption() (localctx ISpawnOptionContext) {
	localctx = NewSpawnOptionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 4, NimaParserRULE_spawnOption)
	p.SetState(131)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case NimaParserT__20:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(116)
			p.Match(NimaParserT__20)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(117)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(118)
			p.expr(0)
		}
		{
			p.SetState(119)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__21:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(121)
			p.Match(NimaParserT__21)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(122)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(123)
			p.expr(0)
		}
		{
			p.SetState(124)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__22:
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(126)
			p.Match(NimaParserT__22)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(127)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(128)
			p.expr(0)
		}
		{
			p.SetState(129)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ICorContext is an interface to support dynamic dispatch.
type ICorContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsCorContext differentiates from other interfaces.
	IsCorContext()
}

type CorContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyCorContext() *CorContext {
	var p = new(CorContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_cor
	return p
}

func InitEmptyCorContext(p *CorContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_cor
}

func (*CorContext) IsCorContext() {}

func NewCorContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *CorContext {
	var p = new(CorContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = NimaParserRULE_cor

	return p
}

func (s *CorContext) GetParser() antlr.Parser { return s.parser }
func (s *CorContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CorContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *CorContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterCor(s)
	}
}

func (s *CorContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitCor(s)
	}
}

func (s *CorContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitCor(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *NimaParser) Cor() (localctx ICorContext) {
	localctx = NewCorContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 6, NimaParserRULE_cor)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(133)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&68702699520) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBoolLitContext is an interface to support dynamic dispatch.
type IBoolLitContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsBoolLitContext differentiates from other interfaces.
	IsBoolLitContext()
}

type BoolLitContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBoolLitContext() *BoolLitContext {
	var p = new(BoolLitContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_boolLit
	return p
}

func InitEmptyBoolLitContext(p *BoolLitContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_boolLit
}

func (*BoolLitContext) IsBoolLitContext() {}

func NewBoolLitContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BoolLitContext {
	var p = new(BoolLitContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = NimaParserRULE_boolLit

	return p
}

func (s *BoolLitContext) GetParser() antlr.Parser { return s.parser }
func (s *BoolLitContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BoolLitContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *BoolLitContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterBoolLit(s)
	}
}

func (s *BoolLitContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitBoolLit(s)
	}
}

func (s *BoolLitContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitBoolLit(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *NimaParser) BoolLit() (localctx IBoolLitContext) {
	localctx = NewBoolLitContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 8, NimaParserRULE_boolLit)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(135)
		_la = p.GetTokenStream().LA(1)

		if !(_la == NimaParserT__35 || _la == NimaParserT__36) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ITipoContext is an interface to support dynamic dispatch.
type ITipoContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsTipoContext differentiates from other interfaces.
	IsTipoContext()
}

type TipoContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyTipoContext() *TipoContext {
	var p = new(TipoContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_tipo
	return p
}

func InitEmptyTipoContext(p *TipoContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_tipo
}

func (*TipoContext) IsTipoContext() {}

func NewTipoContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *TipoContext {
	var p = new(TipoContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = NimaParserRULE_tipo

	return p
}

func (s *TipoContext) GetParser() antlr.Parser { return s.parser }
func (s *TipoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TipoContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *TipoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterTipo(s)
	}
}

func (s *TipoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitTipo(s)
	}
}

func (s *TipoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitTipo(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *NimaParser) Tipo() (localctx ITipoContext) {
	localctx = NewTipoContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 10, NimaParserRULE_tipo)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(137)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&1924145348608) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBlockContext is an interface to support dynamic dispatch.
type IBlockContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllInstrucao() []IInstrucaoContext
	Instrucao(i int) IInstrucaoContext

	// IsBlockContext differentiates from other interfaces.
	IsBlockContext()
}

type BlockContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBlockContext() *BlockContext {
	var p = new(BlockContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_block
	return p
}

func InitEmptyBlockContext(p *BlockContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_block
}

func (*BlockContext) IsBlockContext() {}

func NewBlockContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BlockContext {
	var p = new(BlockContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = NimaParserRULE_block

	return p
}

func (s *BlockContext) GetParser() antlr.Parser { return s.parser }

func (s *BlockContext) AllInstrucao() []IInstrucaoContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IInstrucaoContext); ok {
			len++
		}
	}

	tst := make([]IInstrucaoContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IInstrucaoContext); ok {
			tst[i] = t.(IInstrucaoContext)
			i++
		}
	}

	return tst
}

func (s *BlockContext) Instrucao(i int) IInstrucaoContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IInstrucaoContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IInstrucaoContext)
}

func (s *BlockContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BlockContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *BlockContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterBlock(s)
	}
}

func (s *BlockContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitBlock(s)
	}
}

func (s *BlockContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitBlock(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *NimaParser) Block() (localctx IBlockContext) {
	localctx = NewBlockContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 12, NimaParserRULE_block)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(139)
		p.Match(NimaParserT__40)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	p.SetState(143)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for ((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&2017490) != 0) || _la == NimaParserID {
		{
			p.SetState(140)
			p.Instrucao()
		}

		p.SetState(145)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(146)
		p.Match(NimaParserT__41)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IShapeBodyContext is an interface to support dynamic dispatch.
type IShapeBodyContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AllID() []antlr.TerminalNode
	ID(i int) antlr.TerminalNode
	AllExpr() []IExprContext
	Expr(i int) IExprContext

	// IsShapeBodyContext differentiates from other interfaces.
	IsShapeBodyContext()
}

type ShapeBodyContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyShapeBodyContext() *ShapeBodyContext {
	var p = new(ShapeBodyContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_shapeBody
	return p
}

func InitEmptyShapeBodyContext(p *ShapeBodyContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_shapeBody
}

func (*ShapeBodyContext) IsShapeBodyContext() {}

func NewShapeBodyContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ShapeBodyContext {
	var p = new(ShapeBodyContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = NimaParserRULE_shapeBody

	return p
}

func (s *ShapeBodyContext) GetParser() antlr.Parser { return s.parser }

func (s *ShapeBodyContext) AllID() []antlr.TerminalNode {
	return s.GetTokens(NimaParserID)
}

func (s *ShapeBodyContext) ID(i int) antlr.TerminalNode {
	return s.GetToken(NimaParserID, i)
}

func (s *ShapeBodyContext) AllExpr() []IExprContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExprContext); ok {
			len++
		}
	}

	tst := make([]IExprContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExprContext); ok {
			tst[i] = t.(IExprContext)
			i++
		}
	}

	return tst
}

func (s *ShapeBodyContext) Expr(i int) IExprContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *ShapeBodyContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ShapeBodyContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ShapeBodyContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterShapeBody(s)
	}
}

func (s *ShapeBodyContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitShapeBody(s)
	}
}

func (s *ShapeBodyContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitShapeBody(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *NimaParser) ShapeBody() (localctx IShapeBodyContext) {
	localctx = NewShapeBodyContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 14, NimaParserRULE_shapeBody)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(148)
		p.Match(NimaParserT__40)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(149)
		p.Match(NimaParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(150)
		p.Match(NimaParserT__1)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(151)
		p.expr(0)
	}
	{
		p.SetState(152)
		p.Match(NimaParserT__2)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(153)
		p.Match(NimaParserID)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(154)
		p.Match(NimaParserT__1)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(155)
		p.expr(0)
	}
	{
		p.SetState(156)
		p.Match(NimaParserT__2)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(157)
		p.Match(NimaParserT__41)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IExprContext is an interface to support dynamic dispatch.
type IExprContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsExprContext differentiates from other interfaces.
	IsExprContext()
}

type ExprContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyExprContext() *ExprContext {
	var p = new(ExprContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_expr
	return p
}

func InitEmptyExprContext(p *ExprContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = NimaParserRULE_expr
}

func (*ExprContext) IsExprContext() {}

func NewExprContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ExprContext {
	var p = new(ExprContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = NimaParserRULE_expr

	return p
}

func (s *ExprContext) GetParser() antlr.Parser { return s.parser }

func (s *ExprContext) CopyAll(ctx *ExprContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *ExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ExprContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type VariavelContext struct {
	ExprContext
}

func NewVariavelContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *VariavelContext {
	var p = new(VariavelContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *VariavelContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariavelContext) ID() antlr.TerminalNode {
	return s.GetToken(NimaParserID, 0)
}

func (s *VariavelContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterVariavel(s)
	}
}

func (s *VariavelContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitVariavel(s)
	}
}

func (s *VariavelContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitVariavel(s)

	default:
		return t.VisitChildren(s)
	}
}

type ParentesesContext struct {
	ExprContext
}

func NewParentesesContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ParentesesContext {
	var p = new(ParentesesContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *ParentesesContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ParentesesContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *ParentesesContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterParenteses(s)
	}
}

func (s *ParentesesContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitParenteses(s)
	}
}

func (s *ParentesesContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitParenteses(s)

	default:
		return t.VisitChildren(s)
	}
}

type FuncaoContext struct {
	ExprContext
}

func NewFuncaoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *FuncaoContext {
	var p = new(FuncaoContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *FuncaoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FuncaoContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *FuncaoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterFuncao(s)
	}
}

func (s *FuncaoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitFuncao(s)
	}
}

func (s *FuncaoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitFuncao(s)

	default:
		return t.VisitChildren(s)
	}
}

type OuLogicoContext struct {
	ExprContext
}

func NewOuLogicoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *OuLogicoContext {
	var p = new(OuLogicoContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *OuLogicoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *OuLogicoContext) AllExpr() []IExprContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExprContext); ok {
			len++
		}
	}

	tst := make([]IExprContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExprContext); ok {
			tst[i] = t.(IExprContext)
			i++
		}
	}

	return tst
}

func (s *OuLogicoContext) Expr(i int) IExprContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *OuLogicoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterOuLogico(s)
	}
}

func (s *OuLogicoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitOuLogico(s)
	}
}

func (s *OuLogicoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitOuLogico(s)

	default:
		return t.VisitChildren(s)
	}
}

type ComparacaoContext struct {
	ExprContext
	op antlr.Token
}

func NewComparacaoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ComparacaoContext {
	var p = new(ComparacaoContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *ComparacaoContext) GetOp() antlr.Token { return s.op }

func (s *ComparacaoContext) SetOp(v antlr.Token) { s.op = v }

func (s *ComparacaoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ComparacaoContext) AllExpr() []IExprContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExprContext); ok {
			len++
		}
	}

	tst := make([]IExprContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExprContext); ok {
			tst[i] = t.(IExprContext)
			i++
		}
	}

	return tst
}

func (s *ComparacaoContext) Expr(i int) IExprContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *ComparacaoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterComparacao(s)
	}
}

func (s *ComparacaoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitComparacao(s)
	}
}

func (s *ComparacaoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitComparacao(s)

	default:
		return t.VisitChildren(s)
	}
}

type BooleanoContext struct {
	ExprContext
}

func NewBooleanoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *BooleanoContext {
	var p = new(BooleanoContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *BooleanoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BooleanoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterBooleano(s)
	}
}

func (s *BooleanoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitBooleano(s)
	}
}

func (s *BooleanoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitBooleano(s)

	default:
		return t.VisitChildren(s)
	}
}

type SomaSubContext struct {
	ExprContext
	op antlr.Token
}

func NewSomaSubContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SomaSubContext {
	var p = new(SomaSubContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *SomaSubContext) GetOp() antlr.Token { return s.op }

func (s *SomaSubContext) SetOp(v antlr.Token) { s.op = v }

func (s *SomaSubContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SomaSubContext) AllExpr() []IExprContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExprContext); ok {
			len++
		}
	}

	tst := make([]IExprContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExprContext); ok {
			tst[i] = t.(IExprContext)
			i++
		}
	}

	return tst
}

func (s *SomaSubContext) Expr(i int) IExprContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *SomaSubContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterSomaSub(s)
	}
}

func (s *SomaSubContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitSomaSub(s)
	}
}

func (s *SomaSubContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitSomaSub(s)

	default:
		return t.VisitChildren(s)
	}
}

type TextoContext struct {
	ExprContext
}

func NewTextoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *TextoContext {
	var p = new(TextoContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *TextoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TextoContext) STRING() antlr.TerminalNode {
	return s.GetToken(NimaParserSTRING, 0)
}

func (s *TextoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterTexto(s)
	}
}

func (s *TextoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitTexto(s)
	}
}

func (s *TextoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitTexto(s)

	default:
		return t.VisitChildren(s)
	}
}

type MultDivContext struct {
	ExprContext
	op antlr.Token
}

func NewMultDivContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *MultDivContext {
	var p = new(MultDivContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *MultDivContext) GetOp() antlr.Token { return s.op }

func (s *MultDivContext) SetOp(v antlr.Token) { s.op = v }

func (s *MultDivContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *MultDivContext) AllExpr() []IExprContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExprContext); ok {
			len++
		}
	}

	tst := make([]IExprContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExprContext); ok {
			tst[i] = t.(IExprContext)
			i++
		}
	}

	return tst
}

func (s *MultDivContext) Expr(i int) IExprContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *MultDivContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterMultDiv(s)
	}
}

func (s *MultDivContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitMultDiv(s)
	}
}

func (s *MultDivContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitMultDiv(s)

	default:
		return t.VisitChildren(s)
	}
}

type NegacaoContext struct {
	ExprContext
}

func NewNegacaoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NegacaoContext {
	var p = new(NegacaoContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *NegacaoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NegacaoContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *NegacaoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterNegacao(s)
	}
}

func (s *NegacaoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitNegacao(s)
	}
}

func (s *NegacaoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitNegacao(s)

	default:
		return t.VisitChildren(s)
	}
}

type RealContext struct {
	ExprContext
}

func NewRealContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *RealContext {
	var p = new(RealContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *RealContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RealContext) FLOAT() antlr.TerminalNode {
	return s.GetToken(NimaParserFLOAT, 0)
}

func (s *RealContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterReal(s)
	}
}

func (s *RealContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitReal(s)
	}
}

func (s *RealContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitReal(s)

	default:
		return t.VisitChildren(s)
	}
}

type PiContext struct {
	ExprContext
}

func NewPiContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PiContext {
	var p = new(PiContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *PiContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PiContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterPi(s)
	}
}

func (s *PiContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitPi(s)
	}
}

func (s *PiContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitPi(s)

	default:
		return t.VisitChildren(s)
	}
}

type PotenciaContext struct {
	ExprContext
}

func NewPotenciaContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PotenciaContext {
	var p = new(PotenciaContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *PotenciaContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PotenciaContext) AllExpr() []IExprContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExprContext); ok {
			len++
		}
	}

	tst := make([]IExprContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExprContext); ok {
			tst[i] = t.(IExprContext)
			i++
		}
	}

	return tst
}

func (s *PotenciaContext) Expr(i int) IExprContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *PotenciaContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterPotencia(s)
	}
}

func (s *PotenciaContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitPotencia(s)
	}
}

func (s *PotenciaContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitPotencia(s)

	default:
		return t.VisitChildren(s)
	}
}

type ELogicoContext struct {
	ExprContext
}

func NewELogicoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ELogicoContext {
	var p = new(ELogicoContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *ELogicoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ELogicoContext) AllExpr() []IExprContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExprContext); ok {
			len++
		}
	}

	tst := make([]IExprContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExprContext); ok {
			tst[i] = t.(IExprContext)
			i++
		}
	}

	return tst
}

func (s *ELogicoContext) Expr(i int) IExprContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *ELogicoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterELogico(s)
	}
}

func (s *ELogicoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitELogico(s)
	}
}

func (s *ELogicoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitELogico(s)

	default:
		return t.VisitChildren(s)
	}
}

type NegativoContext struct {
	ExprContext
}

func NewNegativoContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NegativoContext {
	var p = new(NegativoContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *NegativoContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NegativoContext) Expr() IExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExprContext)
}

func (s *NegativoContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterNegativo(s)
	}
}

func (s *NegativoContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitNegativo(s)
	}
}

func (s *NegativoContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitNegativo(s)

	default:
		return t.VisitChildren(s)
	}
}

type InteiroContext struct {
	ExprContext
}

func NewInteiroContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *InteiroContext {
	var p = new(InteiroContext)

	InitEmptyExprContext(&p.ExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExprContext))

	return p
}

func (s *InteiroContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *InteiroContext) INT() antlr.TerminalNode {
	return s.GetToken(NimaParserINT, 0)
}

func (s *InteiroContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.EnterInteiro(s)
	}
}

func (s *InteiroContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(NimaListener); ok {
		listenerT.ExitInteiro(s)
	}
}

func (s *InteiroContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case NimaVisitor:
		return t.VisitInteiro(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *NimaParser) Expr() (localctx IExprContext) {
	return p.expr(0)
}

func (p *NimaParser) expr(_p int) (localctx IExprContext) {
	var _parentctx antlr.ParserRuleContext = p.GetParserRuleContext()

	_parentState := p.GetState()
	localctx = NewExprContext(p, p.GetParserRuleContext(), _parentState)
	var _prevctx IExprContext = localctx
	var _ antlr.ParserRuleContext = _prevctx // TODO: To prevent unused variable warning.
	_startState := 16
	p.EnterRecursionRule(localctx, 16, NimaParserRULE_expr, _p)
	var _la int

	var _alt int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(186)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case NimaParserT__11:
		localctx = NewParentesesContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx

		{
			p.SetState(160)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(161)
			p.expr(0)
		}
		{
			p.SetState(162)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__42:
		localctx = NewNegativoContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(164)
			p.Match(NimaParserT__42)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(165)
			p.expr(15)
		}

	case NimaParserT__43, NimaParserT__44, NimaParserT__45, NimaParserT__46:
		localctx = NewFuncaoContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(166)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&263882790666240) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(167)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(168)
			p.expr(0)
		}
		{
			p.SetState(169)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__47:
		localctx = NewPotenciaContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(171)
			p.Match(NimaParserT__47)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(172)
			p.Match(NimaParserT__11)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(173)
			p.expr(0)
		}
		{
			p.SetState(174)
			p.Match(NimaParserT__48)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(175)
			p.expr(0)
		}
		{
			p.SetState(176)
			p.Match(NimaParserT__12)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__58:
		localctx = NewNegacaoContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(178)
			p.Match(NimaParserT__58)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(179)
			p.expr(9)
		}

	case NimaParserT__61:
		localctx = NewPiContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(180)
			p.Match(NimaParserT__61)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserINT:
		localctx = NewInteiroContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(181)
			p.Match(NimaParserINT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserFLOAT:
		localctx = NewRealContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(182)
			p.Match(NimaParserFLOAT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserSTRING:
		localctx = NewTextoContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(183)
			p.Match(NimaParserSTRING)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case NimaParserT__35, NimaParserT__36:
		localctx = NewBooleanoContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(184)
			_la = p.GetTokenStream().LA(1)

			if !(_la == NimaParserT__35 || _la == NimaParserT__36) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}

	case NimaParserID:
		localctx = NewVariavelContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(185)
			p.Match(NimaParserID)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}
	p.GetParserRuleContext().SetStop(p.GetTokenStream().LT(-1))
	p.SetState(205)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 10, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			if p.GetParseListeners() != nil {
				p.TriggerExitRuleEvent()
			}
			_prevctx = localctx
			p.SetState(203)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}

			switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 9, p.GetParserRuleContext()) {
			case 1:
				localctx = NewMultDivContext(p, NewExprContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, NimaParserRULE_expr)
				p.SetState(188)

				if !(p.Precpred(p.GetParserRuleContext(), 12)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 12)", ""))
					goto errorExit
				}
				{
					p.SetState(189)

					var _lt = p.GetTokenStream().LT(1)

					localctx.(*MultDivContext).op = _lt

					_la = p.GetTokenStream().LA(1)

					if !(_la == NimaParserT__49 || _la == NimaParserT__50) {
						var _ri = p.GetErrorHandler().RecoverInline(p)

						localctx.(*MultDivContext).op = _ri
					} else {
						p.GetErrorHandler().ReportMatch(p)
						p.Consume()
					}
				}
				{
					p.SetState(190)
					p.expr(13)
				}

			case 2:
				localctx = NewSomaSubContext(p, NewExprContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, NimaParserRULE_expr)
				p.SetState(191)

				if !(p.Precpred(p.GetParserRuleContext(), 11)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 11)", ""))
					goto errorExit
				}
				{
					p.SetState(192)

					var _lt = p.GetTokenStream().LT(1)

					localctx.(*SomaSubContext).op = _lt

					_la = p.GetTokenStream().LA(1)

					if !(_la == NimaParserT__42 || _la == NimaParserT__51) {
						var _ri = p.GetErrorHandler().RecoverInline(p)

						localctx.(*SomaSubContext).op = _ri
					} else {
						p.GetErrorHandler().ReportMatch(p)
						p.Consume()
					}
				}
				{
					p.SetState(193)
					p.expr(12)
				}

			case 3:
				localctx = NewComparacaoContext(p, NewExprContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, NimaParserRULE_expr)
				p.SetState(194)

				if !(p.Precpred(p.GetParserRuleContext(), 10)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 10)", ""))
					goto errorExit
				}
				{
					p.SetState(195)

					var _lt = p.GetTokenStream().LT(1)

					localctx.(*ComparacaoContext).op = _lt

					_la = p.GetTokenStream().LA(1)

					if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&567453553048682496) != 0) {
						var _ri = p.GetErrorHandler().RecoverInline(p)

						localctx.(*ComparacaoContext).op = _ri
					} else {
						p.GetErrorHandler().ReportMatch(p)
						p.Consume()
					}
				}
				{
					p.SetState(196)
					p.expr(11)
				}

			case 4:
				localctx = NewELogicoContext(p, NewExprContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, NimaParserRULE_expr)
				p.SetState(197)

				if !(p.Precpred(p.GetParserRuleContext(), 8)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 8)", ""))
					goto errorExit
				}
				{
					p.SetState(198)
					p.Match(NimaParserT__59)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(199)
					p.expr(9)
				}

			case 5:
				localctx = NewOuLogicoContext(p, NewExprContext(p, _parentctx, _parentState))
				p.PushNewRecursionContext(localctx, _startState, NimaParserRULE_expr)
				p.SetState(200)

				if !(p.Precpred(p.GetParserRuleContext(), 7)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 7)", ""))
					goto errorExit
				}
				{
					p.SetState(201)
					p.Match(NimaParserT__60)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(202)
					p.expr(8)
				}

			case antlr.ATNInvalidAltNumber:
				goto errorExit
			}

		}
		p.SetState(207)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 10, p.GetParserRuleContext())
		if p.HasError() {
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.UnrollRecursionContexts(_parentctx)
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

func (p *NimaParser) Sempred(localctx antlr.RuleContext, ruleIndex, predIndex int) bool {
	switch ruleIndex {
	case 8:
		var t *ExprContext = nil
		if localctx != nil {
			t = localctx.(*ExprContext)
		}
		return p.Expr_Sempred(t, predIndex)

	default:
		panic("No predicate with index: " + fmt.Sprint(ruleIndex))
	}
}

func (p *NimaParser) Expr_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	switch predIndex {
	case 0:
		return p.Precpred(p.GetParserRuleContext(), 12)

	case 1:
		return p.Precpred(p.GetParserRuleContext(), 11)

	case 2:
		return p.Precpred(p.GetParserRuleContext(), 10)

	case 3:
		return p.Precpred(p.GetParserRuleContext(), 8)

	case 4:
		return p.Precpred(p.GetParserRuleContext(), 7)

	default:
		panic("No predicate with index: " + fmt.Sprint(predIndex))
	}
}
