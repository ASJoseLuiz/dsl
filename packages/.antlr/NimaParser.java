// Generated from c:\Users\JoseLuiz\go\simlamb\packages\Nima.g4 by ANTLR 4.9.2
import org.antlr.v4.runtime.atn.*;
import org.antlr.v4.runtime.dfa.DFA;
import org.antlr.v4.runtime.*;
import org.antlr.v4.runtime.misc.*;
import org.antlr.v4.runtime.tree.*;
import java.util.List;
import java.util.Iterator;
import java.util.ArrayList;

@SuppressWarnings({"all", "warnings", "unchecked", "unused", "cast"})
public class NimaParser extends Parser {
	static { RuntimeMetaData.checkVersion("4.9.2", RuntimeMetaData.VERSION); }

	protected static final DFA[] _decisionToDFA;
	protected static final PredictionContextCache _sharedContextCache =
		new PredictionContextCache();
	public static final int
		T__0=1, T__1=2, T__2=3, T__3=4, T__4=5, T__5=6, T__6=7, T__7=8, T__8=9, 
		T__9=10, T__10=11, T__11=12, T__12=13, T__13=14, T__14=15, T__15=16, T__16=17, 
		T__17=18, T__18=19, T__19=20, T__20=21, T__21=22, T__22=23, T__23=24, 
		T__24=25, T__25=26, T__26=27, T__27=28, T__28=29, T__29=30, T__30=31, 
		T__31=32, T__32=33, T__33=34, T__34=35, T__35=36, T__36=37, T__37=38, 
		T__38=39, T__39=40, T__40=41, T__41=42, T__42=43, T__43=44, T__44=45, 
		T__45=46, T__46=47, T__47=48, T__48=49, WS=50, COMMENT=51, INT=52, FLOAT=53, 
		STRING=54, ID=55;
	public static final int
		RULE_programa = 0, RULE_instrucao = 1, RULE_spawnOption = 2, RULE_boolLit = 3, 
		RULE_tipo = 4, RULE_block = 5, RULE_shapeBody = 6, RULE_expr = 7;
	private static String[] makeRuleNames() {
		return new String[] {
			"programa", "instrucao", "spawnOption", "boolLit", "tipo", "block", "shapeBody", 
			"expr"
		};
	}
	public static final String[] ruleNames = makeRuleNames();

	private static String[] makeLiteralNames() {
		return new String[] {
			null, "'let'", "'='", "';'", "'if'", "'else'", "'while'", "'for'", "'from'", 
			"'to'", "'step'", "'shape'", "'('", "')'", "'spawn'", "'converge'", "'strength'", 
			"'bounce'", "'maxVelocity'", "'wait'", "'radius'", "'velocity'", "'acceleration'", 
			"'true'", "'false'", "'int'", "'float'", "'string'", "'{'", "'}'", "'-'", 
			"'sin'", "'cos'", "'sqrt'", "'abs'", "'pow'", "','", "'*'", "'/'", "'+'", 
			"'<'", "'>'", "'=='", "'!='", "'>='", "'<='", "'not'", "'and'", "'or'", 
			"'pi'"
		};
	}
	private static final String[] _LITERAL_NAMES = makeLiteralNames();
	private static String[] makeSymbolicNames() {
		return new String[] {
			null, null, null, null, null, null, null, null, null, null, null, null, 
			null, null, null, null, null, null, null, null, null, null, null, null, 
			null, null, null, null, null, null, null, null, null, null, null, null, 
			null, null, null, null, null, null, null, null, null, null, null, null, 
			null, null, "WS", "COMMENT", "INT", "FLOAT", "STRING", "ID"
		};
	}
	private static final String[] _SYMBOLIC_NAMES = makeSymbolicNames();
	public static final Vocabulary VOCABULARY = new VocabularyImpl(_LITERAL_NAMES, _SYMBOLIC_NAMES);

	/**
	 * @deprecated Use {@link #VOCABULARY} instead.
	 */
	@Deprecated
	public static final String[] tokenNames;
	static {
		tokenNames = new String[_SYMBOLIC_NAMES.length];
		for (int i = 0; i < tokenNames.length; i++) {
			tokenNames[i] = VOCABULARY.getLiteralName(i);
			if (tokenNames[i] == null) {
				tokenNames[i] = VOCABULARY.getSymbolicName(i);
			}

			if (tokenNames[i] == null) {
				tokenNames[i] = "<INVALID>";
			}
		}
	}

	@Override
	@Deprecated
	public String[] getTokenNames() {
		return tokenNames;
	}

	@Override

	public Vocabulary getVocabulary() {
		return VOCABULARY;
	}

	@Override
	public String getGrammarFileName() { return "Nima.g4"; }

	@Override
	public String[] getRuleNames() { return ruleNames; }

	@Override
	public String getSerializedATN() { return _serializedATN; }

	@Override
	public ATN getATN() { return _ATN; }

	public NimaParser(TokenStream input) {
		super(input);
		_interp = new ParserATNSimulator(this,_ATN,_decisionToDFA,_sharedContextCache);
	}

	public static class ProgramaContext extends ParserRuleContext {
		public TerminalNode EOF() { return getToken(NimaParser.EOF, 0); }
		public List<InstrucaoContext> instrucao() {
			return getRuleContexts(InstrucaoContext.class);
		}
		public InstrucaoContext instrucao(int i) {
			return getRuleContext(InstrucaoContext.class,i);
		}
		public ProgramaContext(ParserRuleContext parent, int invokingState) {
			super(parent, invokingState);
		}
		@Override public int getRuleIndex() { return RULE_programa; }
	}

	public final ProgramaContext programa() throws RecognitionException {
		ProgramaContext _localctx = new ProgramaContext(_ctx, getState());
		enterRule(_localctx, 0, RULE_programa);
		int _la;
		try {
			enterOuterAlt(_localctx, 1);
			{
			setState(19);
			_errHandler.sync(this);
			_la = _input.LA(1);
			while ((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__0) | (1L << T__3) | (1L << T__5) | (1L << T__6) | (1L << T__10) | (1L << T__13) | (1L << T__14) | (1L << T__16) | (1L << T__17) | (1L << T__18) | (1L << ID))) != 0)) {
				{
				{
				setState(16);
				instrucao();
				}
				}
				setState(21);
				_errHandler.sync(this);
				_la = _input.LA(1);
			}
			setState(22);
			match(EOF);
			}
		}
		catch (RecognitionException re) {
			_localctx.exception = re;
			_errHandler.reportError(this, re);
			_errHandler.recover(this, re);
		}
		finally {
			exitRule();
		}
		return _localctx;
	}

	public static class InstrucaoContext extends ParserRuleContext {
		public InstrucaoContext(ParserRuleContext parent, int invokingState) {
			super(parent, invokingState);
		}
		@Override public int getRuleIndex() { return RULE_instrucao; }
	 
		public InstrucaoContext() { }
		public void copyFrom(InstrucaoContext ctx) {
			super.copyFrom(ctx);
		}
	}
	public static class ParaIntervaloContext extends InstrucaoContext {
		public TerminalNode ID() { return getToken(NimaParser.ID, 0); }
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public BlockContext block() {
			return getRuleContext(BlockContext.class,0);
		}
		public ParaIntervaloContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	public static class MaxVelocityContext extends InstrucaoContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public MaxVelocityContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	public static class EnquantoContext extends InstrucaoContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public BlockContext block() {
			return getRuleContext(BlockContext.class,0);
		}
		public EnquantoContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	public static class SeSenaoContext extends InstrucaoContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public List<BlockContext> block() {
			return getRuleContexts(BlockContext.class);
		}
		public BlockContext block(int i) {
			return getRuleContext(BlockContext.class,i);
		}
		public SeSenaoContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	public static class DeclaracaoContext extends InstrucaoContext {
		public TipoContext tipo() {
			return getRuleContext(TipoContext.class,0);
		}
		public TerminalNode ID() { return getToken(NimaParser.ID, 0); }
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public DeclaracaoContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	public static class ConvergeContext extends InstrucaoContext {
		public TerminalNode ID() { return getToken(NimaParser.ID, 0); }
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public ConvergeContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	public static class BounceContext extends InstrucaoContext {
		public BoolLitContext boolLit() {
			return getRuleContext(BoolLitContext.class,0);
		}
		public BounceContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	public static class DeclaracaoShapeContext extends InstrucaoContext {
		public List<TerminalNode> ID() { return getTokens(NimaParser.ID); }
		public TerminalNode ID(int i) {
			return getToken(NimaParser.ID, i);
		}
		public ShapeBodyContext shapeBody() {
			return getRuleContext(ShapeBodyContext.class,0);
		}
		public DeclaracaoShapeContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	public static class AtribuicaoContext extends InstrucaoContext {
		public TerminalNode ID() { return getToken(NimaParser.ID, 0); }
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public AtribuicaoContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	public static class WaitContext extends InstrucaoContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public WaitContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	public static class SpawnContext extends InstrucaoContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public List<SpawnOptionContext> spawnOption() {
			return getRuleContexts(SpawnOptionContext.class);
		}
		public SpawnOptionContext spawnOption(int i) {
			return getRuleContext(SpawnOptionContext.class,i);
		}
		public SpawnContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}

	public final InstrucaoContext instrucao() throws RecognitionException {
		InstrucaoContext _localctx = new InstrucaoContext(_ctx, getState());
		enterRule(_localctx, 2, RULE_instrucao);
		int _la;
		try {
			setState(108);
			_errHandler.sync(this);
			switch (_input.LA(1)) {
			case T__0:
				_localctx = new DeclaracaoContext(_localctx);
				enterOuterAlt(_localctx, 1);
				{
				setState(24);
				match(T__0);
				setState(25);
				tipo();
				setState(26);
				match(ID);
				setState(27);
				match(T__1);
				setState(28);
				expr(0);
				setState(29);
				match(T__2);
				}
				break;
			case ID:
				_localctx = new AtribuicaoContext(_localctx);
				enterOuterAlt(_localctx, 2);
				{
				setState(31);
				match(ID);
				setState(32);
				match(T__1);
				setState(33);
				expr(0);
				setState(34);
				match(T__2);
				}
				break;
			case T__3:
				_localctx = new SeSenaoContext(_localctx);
				enterOuterAlt(_localctx, 3);
				{
				setState(36);
				match(T__3);
				setState(37);
				expr(0);
				setState(38);
				block();
				setState(41);
				_errHandler.sync(this);
				_la = _input.LA(1);
				if (_la==T__4) {
					{
					setState(39);
					match(T__4);
					setState(40);
					block();
					}
				}

				}
				break;
			case T__5:
				_localctx = new EnquantoContext(_localctx);
				enterOuterAlt(_localctx, 4);
				{
				setState(43);
				match(T__5);
				setState(44);
				expr(0);
				setState(45);
				block();
				}
				break;
			case T__6:
				_localctx = new ParaIntervaloContext(_localctx);
				enterOuterAlt(_localctx, 5);
				{
				setState(47);
				match(T__6);
				setState(48);
				match(ID);
				setState(49);
				match(T__7);
				setState(50);
				expr(0);
				setState(51);
				match(T__8);
				setState(52);
				expr(0);
				setState(55);
				_errHandler.sync(this);
				_la = _input.LA(1);
				if (_la==T__9) {
					{
					setState(53);
					match(T__9);
					setState(54);
					expr(0);
					}
				}

				setState(57);
				block();
				}
				break;
			case T__10:
				_localctx = new DeclaracaoShapeContext(_localctx);
				enterOuterAlt(_localctx, 6);
				{
				setState(59);
				match(T__10);
				setState(60);
				match(ID);
				setState(61);
				match(T__11);
				setState(62);
				match(ID);
				setState(63);
				match(T__12);
				setState(64);
				shapeBody();
				}
				break;
			case T__13:
				_localctx = new SpawnContext(_localctx);
				enterOuterAlt(_localctx, 7);
				{
				setState(65);
				match(T__13);
				setState(66);
				match(T__11);
				setState(67);
				expr(0);
				setState(68);
				match(T__12);
				setState(72);
				_errHandler.sync(this);
				_la = _input.LA(1);
				while ((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__19) | (1L << T__20) | (1L << T__21))) != 0)) {
					{
					{
					setState(69);
					spawnOption();
					}
					}
					setState(74);
					_errHandler.sync(this);
					_la = _input.LA(1);
				}
				setState(75);
				match(T__2);
				}
				break;
			case T__14:
				_localctx = new ConvergeContext(_localctx);
				enterOuterAlt(_localctx, 8);
				{
				setState(77);
				match(T__14);
				setState(78);
				match(ID);
				setState(84);
				_errHandler.sync(this);
				_la = _input.LA(1);
				if (_la==T__7) {
					{
					setState(79);
					match(T__7);
					setState(80);
					expr(0);
					setState(81);
					match(T__8);
					setState(82);
					expr(0);
					}
				}

				setState(86);
				match(T__15);
				setState(87);
				match(T__11);
				setState(88);
				expr(0);
				setState(89);
				match(T__12);
				setState(90);
				match(T__2);
				}
				break;
			case T__16:
				_localctx = new BounceContext(_localctx);
				enterOuterAlt(_localctx, 9);
				{
				setState(92);
				match(T__16);
				setState(93);
				boolLit();
				setState(94);
				match(T__2);
				}
				break;
			case T__17:
				_localctx = new MaxVelocityContext(_localctx);
				enterOuterAlt(_localctx, 10);
				{
				setState(96);
				match(T__17);
				setState(97);
				match(T__11);
				setState(98);
				expr(0);
				setState(99);
				match(T__12);
				setState(100);
				match(T__2);
				}
				break;
			case T__18:
				_localctx = new WaitContext(_localctx);
				enterOuterAlt(_localctx, 11);
				{
				setState(102);
				match(T__18);
				setState(103);
				match(T__11);
				setState(104);
				expr(0);
				setState(105);
				match(T__12);
				setState(106);
				match(T__2);
				}
				break;
			default:
				throw new NoViableAltException(this);
			}
		}
		catch (RecognitionException re) {
			_localctx.exception = re;
			_errHandler.reportError(this, re);
			_errHandler.recover(this, re);
		}
		finally {
			exitRule();
		}
		return _localctx;
	}

	public static class SpawnOptionContext extends ParserRuleContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public SpawnOptionContext(ParserRuleContext parent, int invokingState) {
			super(parent, invokingState);
		}
		@Override public int getRuleIndex() { return RULE_spawnOption; }
	}

	public final SpawnOptionContext spawnOption() throws RecognitionException {
		SpawnOptionContext _localctx = new SpawnOptionContext(_ctx, getState());
		enterRule(_localctx, 4, RULE_spawnOption);
		try {
			setState(125);
			_errHandler.sync(this);
			switch (_input.LA(1)) {
			case T__19:
				enterOuterAlt(_localctx, 1);
				{
				setState(110);
				match(T__19);
				setState(111);
				match(T__11);
				setState(112);
				expr(0);
				setState(113);
				match(T__12);
				}
				break;
			case T__20:
				enterOuterAlt(_localctx, 2);
				{
				setState(115);
				match(T__20);
				setState(116);
				match(T__11);
				setState(117);
				expr(0);
				setState(118);
				match(T__12);
				}
				break;
			case T__21:
				enterOuterAlt(_localctx, 3);
				{
				setState(120);
				match(T__21);
				setState(121);
				match(T__11);
				setState(122);
				expr(0);
				setState(123);
				match(T__12);
				}
				break;
			default:
				throw new NoViableAltException(this);
			}
		}
		catch (RecognitionException re) {
			_localctx.exception = re;
			_errHandler.reportError(this, re);
			_errHandler.recover(this, re);
		}
		finally {
			exitRule();
		}
		return _localctx;
	}

	public static class BoolLitContext extends ParserRuleContext {
		public BoolLitContext(ParserRuleContext parent, int invokingState) {
			super(parent, invokingState);
		}
		@Override public int getRuleIndex() { return RULE_boolLit; }
	}

	public final BoolLitContext boolLit() throws RecognitionException {
		BoolLitContext _localctx = new BoolLitContext(_ctx, getState());
		enterRule(_localctx, 6, RULE_boolLit);
		int _la;
		try {
			enterOuterAlt(_localctx, 1);
			{
			setState(127);
			_la = _input.LA(1);
			if ( !(_la==T__22 || _la==T__23) ) {
			_errHandler.recoverInline(this);
			}
			else {
				if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
				_errHandler.reportMatch(this);
				consume();
			}
			}
		}
		catch (RecognitionException re) {
			_localctx.exception = re;
			_errHandler.reportError(this, re);
			_errHandler.recover(this, re);
		}
		finally {
			exitRule();
		}
		return _localctx;
	}

	public static class TipoContext extends ParserRuleContext {
		public TipoContext(ParserRuleContext parent, int invokingState) {
			super(parent, invokingState);
		}
		@Override public int getRuleIndex() { return RULE_tipo; }
	}

	public final TipoContext tipo() throws RecognitionException {
		TipoContext _localctx = new TipoContext(_ctx, getState());
		enterRule(_localctx, 8, RULE_tipo);
		int _la;
		try {
			enterOuterAlt(_localctx, 1);
			{
			setState(129);
			_la = _input.LA(1);
			if ( !((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__24) | (1L << T__25) | (1L << T__26))) != 0)) ) {
			_errHandler.recoverInline(this);
			}
			else {
				if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
				_errHandler.reportMatch(this);
				consume();
			}
			}
		}
		catch (RecognitionException re) {
			_localctx.exception = re;
			_errHandler.reportError(this, re);
			_errHandler.recover(this, re);
		}
		finally {
			exitRule();
		}
		return _localctx;
	}

	public static class BlockContext extends ParserRuleContext {
		public List<InstrucaoContext> instrucao() {
			return getRuleContexts(InstrucaoContext.class);
		}
		public InstrucaoContext instrucao(int i) {
			return getRuleContext(InstrucaoContext.class,i);
		}
		public BlockContext(ParserRuleContext parent, int invokingState) {
			super(parent, invokingState);
		}
		@Override public int getRuleIndex() { return RULE_block; }
	}

	public final BlockContext block() throws RecognitionException {
		BlockContext _localctx = new BlockContext(_ctx, getState());
		enterRule(_localctx, 10, RULE_block);
		int _la;
		try {
			enterOuterAlt(_localctx, 1);
			{
			setState(131);
			match(T__27);
			setState(135);
			_errHandler.sync(this);
			_la = _input.LA(1);
			while ((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__0) | (1L << T__3) | (1L << T__5) | (1L << T__6) | (1L << T__10) | (1L << T__13) | (1L << T__14) | (1L << T__16) | (1L << T__17) | (1L << T__18) | (1L << ID))) != 0)) {
				{
				{
				setState(132);
				instrucao();
				}
				}
				setState(137);
				_errHandler.sync(this);
				_la = _input.LA(1);
			}
			setState(138);
			match(T__28);
			}
		}
		catch (RecognitionException re) {
			_localctx.exception = re;
			_errHandler.reportError(this, re);
			_errHandler.recover(this, re);
		}
		finally {
			exitRule();
		}
		return _localctx;
	}

	public static class ShapeBodyContext extends ParserRuleContext {
		public List<TerminalNode> ID() { return getTokens(NimaParser.ID); }
		public TerminalNode ID(int i) {
			return getToken(NimaParser.ID, i);
		}
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public ShapeBodyContext(ParserRuleContext parent, int invokingState) {
			super(parent, invokingState);
		}
		@Override public int getRuleIndex() { return RULE_shapeBody; }
	}

	public final ShapeBodyContext shapeBody() throws RecognitionException {
		ShapeBodyContext _localctx = new ShapeBodyContext(_ctx, getState());
		enterRule(_localctx, 12, RULE_shapeBody);
		try {
			enterOuterAlt(_localctx, 1);
			{
			setState(140);
			match(T__27);
			setState(141);
			match(ID);
			setState(142);
			match(T__1);
			setState(143);
			expr(0);
			setState(144);
			match(T__2);
			setState(145);
			match(ID);
			setState(146);
			match(T__1);
			setState(147);
			expr(0);
			setState(148);
			match(T__2);
			setState(149);
			match(T__28);
			}
		}
		catch (RecognitionException re) {
			_localctx.exception = re;
			_errHandler.reportError(this, re);
			_errHandler.recover(this, re);
		}
		finally {
			exitRule();
		}
		return _localctx;
	}

	public static class ExprContext extends ParserRuleContext {
		public ExprContext(ParserRuleContext parent, int invokingState) {
			super(parent, invokingState);
		}
		@Override public int getRuleIndex() { return RULE_expr; }
	 
		public ExprContext() { }
		public void copyFrom(ExprContext ctx) {
			super.copyFrom(ctx);
		}
	}
	public static class VariavelContext extends ExprContext {
		public TerminalNode ID() { return getToken(NimaParser.ID, 0); }
		public VariavelContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class ParentesesContext extends ExprContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public ParentesesContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class FuncaoContext extends ExprContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public FuncaoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class OuLogicoContext extends ExprContext {
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public OuLogicoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class ComparacaoContext extends ExprContext {
		public Token op;
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public ComparacaoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class BooleanoContext extends ExprContext {
		public BooleanoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class SomaSubContext extends ExprContext {
		public Token op;
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public SomaSubContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class TextoContext extends ExprContext {
		public TerminalNode STRING() { return getToken(NimaParser.STRING, 0); }
		public TextoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class MultDivContext extends ExprContext {
		public Token op;
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public MultDivContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class NegacaoContext extends ExprContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public NegacaoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class RealContext extends ExprContext {
		public TerminalNode FLOAT() { return getToken(NimaParser.FLOAT, 0); }
		public RealContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class PiContext extends ExprContext {
		public PiContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class PotenciaContext extends ExprContext {
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public PotenciaContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class ELogicoContext extends ExprContext {
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public ELogicoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class NegativoContext extends ExprContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public NegativoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	public static class InteiroContext extends ExprContext {
		public TerminalNode INT() { return getToken(NimaParser.INT, 0); }
		public InteiroContext(ExprContext ctx) { copyFrom(ctx); }
	}

	public final ExprContext expr() throws RecognitionException {
		return expr(0);
	}

	private ExprContext expr(int _p) throws RecognitionException {
		ParserRuleContext _parentctx = _ctx;
		int _parentState = getState();
		ExprContext _localctx = new ExprContext(_ctx, _parentState);
		ExprContext _prevctx = _localctx;
		int _startState = 14;
		enterRecursionRule(_localctx, 14, RULE_expr, _p);
		int _la;
		try {
			int _alt;
			enterOuterAlt(_localctx, 1);
			{
			setState(178);
			_errHandler.sync(this);
			switch (_input.LA(1)) {
			case T__11:
				{
				_localctx = new ParentesesContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;

				setState(152);
				match(T__11);
				setState(153);
				expr(0);
				setState(154);
				match(T__12);
				}
				break;
			case T__29:
				{
				_localctx = new NegativoContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(156);
				match(T__29);
				setState(157);
				expr(15);
				}
				break;
			case T__30:
			case T__31:
			case T__32:
			case T__33:
				{
				_localctx = new FuncaoContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(158);
				_la = _input.LA(1);
				if ( !((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__30) | (1L << T__31) | (1L << T__32) | (1L << T__33))) != 0)) ) {
				_errHandler.recoverInline(this);
				}
				else {
					if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
					_errHandler.reportMatch(this);
					consume();
				}
				setState(159);
				match(T__11);
				setState(160);
				expr(0);
				setState(161);
				match(T__12);
				}
				break;
			case T__34:
				{
				_localctx = new PotenciaContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(163);
				match(T__34);
				setState(164);
				match(T__11);
				setState(165);
				expr(0);
				setState(166);
				match(T__35);
				setState(167);
				expr(0);
				setState(168);
				match(T__12);
				}
				break;
			case T__45:
				{
				_localctx = new NegacaoContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(170);
				match(T__45);
				setState(171);
				expr(9);
				}
				break;
			case T__48:
				{
				_localctx = new PiContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(172);
				match(T__48);
				}
				break;
			case INT:
				{
				_localctx = new InteiroContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(173);
				match(INT);
				}
				break;
			case FLOAT:
				{
				_localctx = new RealContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(174);
				match(FLOAT);
				}
				break;
			case STRING:
				{
				_localctx = new TextoContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(175);
				match(STRING);
				}
				break;
			case T__22:
			case T__23:
				{
				_localctx = new BooleanoContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(176);
				_la = _input.LA(1);
				if ( !(_la==T__22 || _la==T__23) ) {
				_errHandler.recoverInline(this);
				}
				else {
					if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
					_errHandler.reportMatch(this);
					consume();
				}
				}
				break;
			case ID:
				{
				_localctx = new VariavelContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(177);
				match(ID);
				}
				break;
			default:
				throw new NoViableAltException(this);
			}
			_ctx.stop = _input.LT(-1);
			setState(197);
			_errHandler.sync(this);
			_alt = getInterpreter().adaptivePredict(_input,10,_ctx);
			while ( _alt!=2 && _alt!=org.antlr.v4.runtime.atn.ATN.INVALID_ALT_NUMBER ) {
				if ( _alt==1 ) {
					if ( _parseListeners!=null ) triggerExitRuleEvent();
					_prevctx = _localctx;
					{
					setState(195);
					_errHandler.sync(this);
					switch ( getInterpreter().adaptivePredict(_input,9,_ctx) ) {
					case 1:
						{
						_localctx = new MultDivContext(new ExprContext(_parentctx, _parentState));
						pushNewRecursionContext(_localctx, _startState, RULE_expr);
						setState(180);
						if (!(precpred(_ctx, 12))) throw new FailedPredicateException(this, "precpred(_ctx, 12)");
						setState(181);
						((MultDivContext)_localctx).op = _input.LT(1);
						_la = _input.LA(1);
						if ( !(_la==T__36 || _la==T__37) ) {
							((MultDivContext)_localctx).op = (Token)_errHandler.recoverInline(this);
						}
						else {
							if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
							_errHandler.reportMatch(this);
							consume();
						}
						setState(182);
						expr(13);
						}
						break;
					case 2:
						{
						_localctx = new SomaSubContext(new ExprContext(_parentctx, _parentState));
						pushNewRecursionContext(_localctx, _startState, RULE_expr);
						setState(183);
						if (!(precpred(_ctx, 11))) throw new FailedPredicateException(this, "precpred(_ctx, 11)");
						setState(184);
						((SomaSubContext)_localctx).op = _input.LT(1);
						_la = _input.LA(1);
						if ( !(_la==T__29 || _la==T__38) ) {
							((SomaSubContext)_localctx).op = (Token)_errHandler.recoverInline(this);
						}
						else {
							if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
							_errHandler.reportMatch(this);
							consume();
						}
						setState(185);
						expr(12);
						}
						break;
					case 3:
						{
						_localctx = new ComparacaoContext(new ExprContext(_parentctx, _parentState));
						pushNewRecursionContext(_localctx, _startState, RULE_expr);
						setState(186);
						if (!(precpred(_ctx, 10))) throw new FailedPredicateException(this, "precpred(_ctx, 10)");
						setState(187);
						((ComparacaoContext)_localctx).op = _input.LT(1);
						_la = _input.LA(1);
						if ( !((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__39) | (1L << T__40) | (1L << T__41) | (1L << T__42) | (1L << T__43) | (1L << T__44))) != 0)) ) {
							((ComparacaoContext)_localctx).op = (Token)_errHandler.recoverInline(this);
						}
						else {
							if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
							_errHandler.reportMatch(this);
							consume();
						}
						setState(188);
						expr(11);
						}
						break;
					case 4:
						{
						_localctx = new ELogicoContext(new ExprContext(_parentctx, _parentState));
						pushNewRecursionContext(_localctx, _startState, RULE_expr);
						setState(189);
						if (!(precpred(_ctx, 8))) throw new FailedPredicateException(this, "precpred(_ctx, 8)");
						setState(190);
						match(T__46);
						setState(191);
						expr(9);
						}
						break;
					case 5:
						{
						_localctx = new OuLogicoContext(new ExprContext(_parentctx, _parentState));
						pushNewRecursionContext(_localctx, _startState, RULE_expr);
						setState(192);
						if (!(precpred(_ctx, 7))) throw new FailedPredicateException(this, "precpred(_ctx, 7)");
						setState(193);
						match(T__47);
						setState(194);
						expr(8);
						}
						break;
					}
					} 
				}
				setState(199);
				_errHandler.sync(this);
				_alt = getInterpreter().adaptivePredict(_input,10,_ctx);
			}
			}
		}
		catch (RecognitionException re) {
			_localctx.exception = re;
			_errHandler.reportError(this, re);
			_errHandler.recover(this, re);
		}
		finally {
			unrollRecursionContexts(_parentctx);
		}
		return _localctx;
	}

	public boolean sempred(RuleContext _localctx, int ruleIndex, int predIndex) {
		switch (ruleIndex) {
		case 7:
			return expr_sempred((ExprContext)_localctx, predIndex);
		}
		return true;
	}
	private boolean expr_sempred(ExprContext _localctx, int predIndex) {
		switch (predIndex) {
		case 0:
			return precpred(_ctx, 12);
		case 1:
			return precpred(_ctx, 11);
		case 2:
			return precpred(_ctx, 10);
		case 3:
			return precpred(_ctx, 8);
		case 4:
			return precpred(_ctx, 7);
		}
		return true;
	}

	public static final String _serializedATN =
		"\3\u608b\ua72a\u8133\ub9ed\u417c\u3be7\u7786\u5964\39\u00cb\4\2\t\2\4"+
		"\3\t\3\4\4\t\4\4\5\t\5\4\6\t\6\4\7\t\7\4\b\t\b\4\t\t\t\3\2\7\2\24\n\2"+
		"\f\2\16\2\27\13\2\3\2\3\2\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3"+
		"\3\3\3\3\3\3\3\3\3\3\3\3\5\3,\n\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3"+
		"\3\3\3\3\3\3\5\3:\n\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3"+
		"\3\3\7\3I\n\3\f\3\16\3L\13\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\5\3W"+
		"\n\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3"+
		"\3\3\3\3\3\3\3\3\3\3\3\5\3o\n\3\3\4\3\4\3\4\3\4\3\4\3\4\3\4\3\4\3\4\3"+
		"\4\3\4\3\4\3\4\3\4\3\4\5\4\u0080\n\4\3\5\3\5\3\6\3\6\3\7\3\7\7\7\u0088"+
		"\n\7\f\7\16\7\u008b\13\7\3\7\3\7\3\b\3\b\3\b\3\b\3\b\3\b\3\b\3\b\3\b\3"+
		"\b\3\b\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t"+
		"\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\5\t\u00b5\n\t\3\t\3\t\3\t"+
		"\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\7\t\u00c6\n\t\f\t\16"+
		"\t\u00c9\13\t\3\t\2\3\20\n\2\4\6\b\n\f\16\20\2\b\3\2\31\32\3\2\33\35\3"+
		"\2!$\3\2\'(\4\2  ))\3\2*/\2\u00e3\2\25\3\2\2\2\4n\3\2\2\2\6\177\3\2\2"+
		"\2\b\u0081\3\2\2\2\n\u0083\3\2\2\2\f\u0085\3\2\2\2\16\u008e\3\2\2\2\20"+
		"\u00b4\3\2\2\2\22\24\5\4\3\2\23\22\3\2\2\2\24\27\3\2\2\2\25\23\3\2\2\2"+
		"\25\26\3\2\2\2\26\30\3\2\2\2\27\25\3\2\2\2\30\31\7\2\2\3\31\3\3\2\2\2"+
		"\32\33\7\3\2\2\33\34\5\n\6\2\34\35\79\2\2\35\36\7\4\2\2\36\37\5\20\t\2"+
		"\37 \7\5\2\2 o\3\2\2\2!\"\79\2\2\"#\7\4\2\2#$\5\20\t\2$%\7\5\2\2%o\3\2"+
		"\2\2&\'\7\6\2\2\'(\5\20\t\2(+\5\f\7\2)*\7\7\2\2*,\5\f\7\2+)\3\2\2\2+,"+
		"\3\2\2\2,o\3\2\2\2-.\7\b\2\2./\5\20\t\2/\60\5\f\7\2\60o\3\2\2\2\61\62"+
		"\7\t\2\2\62\63\79\2\2\63\64\7\n\2\2\64\65\5\20\t\2\65\66\7\13\2\2\669"+
		"\5\20\t\2\678\7\f\2\28:\5\20\t\29\67\3\2\2\29:\3\2\2\2:;\3\2\2\2;<\5\f"+
		"\7\2<o\3\2\2\2=>\7\r\2\2>?\79\2\2?@\7\16\2\2@A\79\2\2AB\7\17\2\2Bo\5\16"+
		"\b\2CD\7\20\2\2DE\7\16\2\2EF\5\20\t\2FJ\7\17\2\2GI\5\6\4\2HG\3\2\2\2I"+
		"L\3\2\2\2JH\3\2\2\2JK\3\2\2\2KM\3\2\2\2LJ\3\2\2\2MN\7\5\2\2No\3\2\2\2"+
		"OP\7\21\2\2PV\79\2\2QR\7\n\2\2RS\5\20\t\2ST\7\13\2\2TU\5\20\t\2UW\3\2"+
		"\2\2VQ\3\2\2\2VW\3\2\2\2WX\3\2\2\2XY\7\22\2\2YZ\7\16\2\2Z[\5\20\t\2[\\"+
		"\7\17\2\2\\]\7\5\2\2]o\3\2\2\2^_\7\23\2\2_`\5\b\5\2`a\7\5\2\2ao\3\2\2"+
		"\2bc\7\24\2\2cd\7\16\2\2de\5\20\t\2ef\7\17\2\2fg\7\5\2\2go\3\2\2\2hi\7"+
		"\25\2\2ij\7\16\2\2jk\5\20\t\2kl\7\17\2\2lm\7\5\2\2mo\3\2\2\2n\32\3\2\2"+
		"\2n!\3\2\2\2n&\3\2\2\2n-\3\2\2\2n\61\3\2\2\2n=\3\2\2\2nC\3\2\2\2nO\3\2"+
		"\2\2n^\3\2\2\2nb\3\2\2\2nh\3\2\2\2o\5\3\2\2\2pq\7\26\2\2qr\7\16\2\2rs"+
		"\5\20\t\2st\7\17\2\2t\u0080\3\2\2\2uv\7\27\2\2vw\7\16\2\2wx\5\20\t\2x"+
		"y\7\17\2\2y\u0080\3\2\2\2z{\7\30\2\2{|\7\16\2\2|}\5\20\t\2}~\7\17\2\2"+
		"~\u0080\3\2\2\2\177p\3\2\2\2\177u\3\2\2\2\177z\3\2\2\2\u0080\7\3\2\2\2"+
		"\u0081\u0082\t\2\2\2\u0082\t\3\2\2\2\u0083\u0084\t\3\2\2\u0084\13\3\2"+
		"\2\2\u0085\u0089\7\36\2\2\u0086\u0088\5\4\3\2\u0087\u0086\3\2\2\2\u0088"+
		"\u008b\3\2\2\2\u0089\u0087\3\2\2\2\u0089\u008a\3\2\2\2\u008a\u008c\3\2"+
		"\2\2\u008b\u0089\3\2\2\2\u008c\u008d\7\37\2\2\u008d\r\3\2\2\2\u008e\u008f"+
		"\7\36\2\2\u008f\u0090\79\2\2\u0090\u0091\7\4\2\2\u0091\u0092\5\20\t\2"+
		"\u0092\u0093\7\5\2\2\u0093\u0094\79\2\2\u0094\u0095\7\4\2\2\u0095\u0096"+
		"\5\20\t\2\u0096\u0097\7\5\2\2\u0097\u0098\7\37\2\2\u0098\17\3\2\2\2\u0099"+
		"\u009a\b\t\1\2\u009a\u009b\7\16\2\2\u009b\u009c\5\20\t\2\u009c\u009d\7"+
		"\17\2\2\u009d\u00b5\3\2\2\2\u009e\u009f\7 \2\2\u009f\u00b5\5\20\t\21\u00a0"+
		"\u00a1\t\4\2\2\u00a1\u00a2\7\16\2\2\u00a2\u00a3\5\20\t\2\u00a3\u00a4\7"+
		"\17\2\2\u00a4\u00b5\3\2\2\2\u00a5\u00a6\7%\2\2\u00a6\u00a7\7\16\2\2\u00a7"+
		"\u00a8\5\20\t\2\u00a8\u00a9\7&\2\2\u00a9\u00aa\5\20\t\2\u00aa\u00ab\7"+
		"\17\2\2\u00ab\u00b5\3\2\2\2\u00ac\u00ad\7\60\2\2\u00ad\u00b5\5\20\t\13"+
		"\u00ae\u00b5\7\63\2\2\u00af\u00b5\7\66\2\2\u00b0\u00b5\7\67\2\2\u00b1"+
		"\u00b5\78\2\2\u00b2\u00b5\t\2\2\2\u00b3\u00b5\79\2\2\u00b4\u0099\3\2\2"+
		"\2\u00b4\u009e\3\2\2\2\u00b4\u00a0\3\2\2\2\u00b4\u00a5\3\2\2\2\u00b4\u00ac"+
		"\3\2\2\2\u00b4\u00ae\3\2\2\2\u00b4\u00af\3\2\2\2\u00b4\u00b0\3\2\2\2\u00b4"+
		"\u00b1\3\2\2\2\u00b4\u00b2\3\2\2\2\u00b4\u00b3\3\2\2\2\u00b5\u00c7\3\2"+
		"\2\2\u00b6\u00b7\f\16\2\2\u00b7\u00b8\t\5\2\2\u00b8\u00c6\5\20\t\17\u00b9"+
		"\u00ba\f\r\2\2\u00ba\u00bb\t\6\2\2\u00bb\u00c6\5\20\t\16\u00bc\u00bd\f"+
		"\f\2\2\u00bd\u00be\t\7\2\2\u00be\u00c6\5\20\t\r\u00bf\u00c0\f\n\2\2\u00c0"+
		"\u00c1\7\61\2\2\u00c1\u00c6\5\20\t\13\u00c2\u00c3\f\t\2\2\u00c3\u00c4"+
		"\7\62\2\2\u00c4\u00c6\5\20\t\n\u00c5\u00b6\3\2\2\2\u00c5\u00b9\3\2\2\2"+
		"\u00c5\u00bc\3\2\2\2\u00c5\u00bf\3\2\2\2\u00c5\u00c2\3\2\2\2\u00c6\u00c9"+
		"\3\2\2\2\u00c7\u00c5\3\2\2\2\u00c7\u00c8\3\2\2\2\u00c8\21\3\2\2\2\u00c9"+
		"\u00c7\3\2\2\2\r\25+9JVn\177\u0089\u00b4\u00c5\u00c7";
	public static final ATN _ATN =
		new ATNDeserializer().deserialize(_serializedATN.toCharArray());
	static {
		_decisionToDFA = new DFA[_ATN.getNumberOfDecisions()];
		for (int i = 0; i < _ATN.getNumberOfDecisions(); i++) {
			_decisionToDFA[i] = new DFA(_ATN.getDecisionState(i), i);
		}
	}
}