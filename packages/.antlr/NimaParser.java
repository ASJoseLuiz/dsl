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
		T__45=46, T__46=47, T__47=48, T__48=49, T__49=50, T__50=51, T__51=52, 
		T__52=53, T__53=54, T__54=55, T__55=56, T__56=57, T__57=58, T__58=59, 
		T__59=60, T__60=61, T__61=62, WS=63, COMMENT=64, INT=65, FLOAT=66, STRING=67, 
		ID=68;
	public static final int
		RULE_programa = 0, RULE_instrucao = 1, RULE_spawnOption = 2, RULE_cor = 3, 
		RULE_boolLit = 4, RULE_tipo = 5, RULE_block = 6, RULE_shapeBody = 7, RULE_expr = 8;
	private static String[] makeRuleNames() {
		return new String[] {
			"programa", "instrucao", "spawnOption", "cor", "boolLit", "tipo", "block", 
			"shapeBody", "expr"
		};
	}
	public static final String[] ruleNames = makeRuleNames();

	private static String[] makeLiteralNames() {
		return new String[] {
			null, "'let'", "'='", "';'", "'if'", "'else'", "'while'", "'for'", "'from'", 
			"'to'", "'step'", "'shape'", "'('", "')'", "'spawn'", "'converge'", "'strength'", 
			"'color'", "'bounce'", "'maxVelocity'", "'wait'", "'radius'", "'velocity'", 
			"'acceleration'", "'red'", "'blue'", "'purple'", "'white'", "'green'", 
			"'yellow'", "'orange'", "'black'", "'cyan'", "'magenta'", "'pink'", "'gray'", 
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
			null, null, null, null, null, null, null, null, null, null, null, null, 
			null, null, null, "WS", "COMMENT", "INT", "FLOAT", "STRING", "ID"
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
			setState(21);
			_errHandler.sync(this);
			_la = _input.LA(1);
			while ((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__0) | (1L << T__3) | (1L << T__5) | (1L << T__6) | (1L << T__10) | (1L << T__13) | (1L << T__14) | (1L << T__16) | (1L << T__17) | (1L << T__18) | (1L << T__19))) != 0) || _la==ID) {
				{
				{
				setState(18);
				instrucao();
				}
				}
				setState(23);
				_errHandler.sync(this);
				_la = _input.LA(1);
			}
			setState(24);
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
	public static class ColorContext extends InstrucaoContext {
		public CorContext cor() {
			return getRuleContext(CorContext.class,0);
		}
		public ColorContext(InstrucaoContext ctx) { copyFrom(ctx); }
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
			setState(114);
			_errHandler.sync(this);
			switch (_input.LA(1)) {
			case T__0:
				_localctx = new DeclaracaoContext(_localctx);
				enterOuterAlt(_localctx, 1);
				{
				setState(26);
				match(T__0);
				setState(27);
				tipo();
				setState(28);
				match(ID);
				setState(29);
				match(T__1);
				setState(30);
				expr(0);
				setState(31);
				match(T__2);
				}
				break;
			case ID:
				_localctx = new AtribuicaoContext(_localctx);
				enterOuterAlt(_localctx, 2);
				{
				setState(33);
				match(ID);
				setState(34);
				match(T__1);
				setState(35);
				expr(0);
				setState(36);
				match(T__2);
				}
				break;
			case T__3:
				_localctx = new SeSenaoContext(_localctx);
				enterOuterAlt(_localctx, 3);
				{
				setState(38);
				match(T__3);
				setState(39);
				expr(0);
				setState(40);
				block();
				setState(43);
				_errHandler.sync(this);
				_la = _input.LA(1);
				if (_la==T__4) {
					{
					setState(41);
					match(T__4);
					setState(42);
					block();
					}
				}

				}
				break;
			case T__5:
				_localctx = new EnquantoContext(_localctx);
				enterOuterAlt(_localctx, 4);
				{
				setState(45);
				match(T__5);
				setState(46);
				expr(0);
				setState(47);
				block();
				}
				break;
			case T__6:
				_localctx = new ParaIntervaloContext(_localctx);
				enterOuterAlt(_localctx, 5);
				{
				setState(49);
				match(T__6);
				setState(50);
				match(ID);
				setState(51);
				match(T__7);
				setState(52);
				expr(0);
				setState(53);
				match(T__8);
				setState(54);
				expr(0);
				setState(57);
				_errHandler.sync(this);
				_la = _input.LA(1);
				if (_la==T__9) {
					{
					setState(55);
					match(T__9);
					setState(56);
					expr(0);
					}
				}

				setState(59);
				block();
				}
				break;
			case T__10:
				_localctx = new DeclaracaoShapeContext(_localctx);
				enterOuterAlt(_localctx, 6);
				{
				setState(61);
				match(T__10);
				setState(62);
				match(ID);
				setState(63);
				match(T__11);
				setState(64);
				match(ID);
				setState(65);
				match(T__12);
				setState(66);
				shapeBody();
				}
				break;
			case T__13:
				_localctx = new SpawnContext(_localctx);
				enterOuterAlt(_localctx, 7);
				{
				setState(67);
				match(T__13);
				setState(68);
				match(T__11);
				setState(69);
				expr(0);
				setState(70);
				match(T__12);
				setState(74);
				_errHandler.sync(this);
				_la = _input.LA(1);
				while ((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__20) | (1L << T__21) | (1L << T__22))) != 0)) {
					{
					{
					setState(71);
					spawnOption();
					}
					}
					setState(76);
					_errHandler.sync(this);
					_la = _input.LA(1);
				}
				setState(77);
				match(T__2);
				}
				break;
			case T__14:
				_localctx = new ConvergeContext(_localctx);
				enterOuterAlt(_localctx, 8);
				{
				setState(79);
				match(T__14);
				setState(80);
				match(ID);
				setState(86);
				_errHandler.sync(this);
				_la = _input.LA(1);
				if (_la==T__7) {
					{
					setState(81);
					match(T__7);
					setState(82);
					expr(0);
					setState(83);
					match(T__8);
					setState(84);
					expr(0);
					}
				}

				setState(88);
				match(T__15);
				setState(89);
				match(T__11);
				setState(90);
				expr(0);
				setState(91);
				match(T__12);
				setState(92);
				match(T__2);
				}
				break;
			case T__16:
				_localctx = new ColorContext(_localctx);
				enterOuterAlt(_localctx, 9);
				{
				setState(94);
				match(T__16);
				setState(95);
				cor();
				setState(96);
				match(T__2);
				}
				break;
			case T__17:
				_localctx = new BounceContext(_localctx);
				enterOuterAlt(_localctx, 10);
				{
				setState(98);
				match(T__17);
				setState(99);
				boolLit();
				setState(100);
				match(T__2);
				}
				break;
			case T__18:
				_localctx = new MaxVelocityContext(_localctx);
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
			case T__19:
				_localctx = new WaitContext(_localctx);
				enterOuterAlt(_localctx, 12);
				{
				setState(108);
				match(T__19);
				setState(109);
				match(T__11);
				setState(110);
				expr(0);
				setState(111);
				match(T__12);
				setState(112);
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
			setState(131);
			_errHandler.sync(this);
			switch (_input.LA(1)) {
			case T__20:
				enterOuterAlt(_localctx, 1);
				{
				setState(116);
				match(T__20);
				setState(117);
				match(T__11);
				setState(118);
				expr(0);
				setState(119);
				match(T__12);
				}
				break;
			case T__21:
				enterOuterAlt(_localctx, 2);
				{
				setState(121);
				match(T__21);
				setState(122);
				match(T__11);
				setState(123);
				expr(0);
				setState(124);
				match(T__12);
				}
				break;
			case T__22:
				enterOuterAlt(_localctx, 3);
				{
				setState(126);
				match(T__22);
				setState(127);
				match(T__11);
				setState(128);
				expr(0);
				setState(129);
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

	public static class CorContext extends ParserRuleContext {
		public CorContext(ParserRuleContext parent, int invokingState) {
			super(parent, invokingState);
		}
		@Override public int getRuleIndex() { return RULE_cor; }
	}

	public final CorContext cor() throws RecognitionException {
		CorContext _localctx = new CorContext(_ctx, getState());
		enterRule(_localctx, 6, RULE_cor);
		int _la;
		try {
			enterOuterAlt(_localctx, 1);
			{
			setState(133);
			_la = _input.LA(1);
			if ( !((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__23) | (1L << T__24) | (1L << T__25) | (1L << T__26) | (1L << T__27) | (1L << T__28) | (1L << T__29) | (1L << T__30) | (1L << T__31) | (1L << T__32) | (1L << T__33) | (1L << T__34))) != 0)) ) {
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

	public static class BoolLitContext extends ParserRuleContext {
		public BoolLitContext(ParserRuleContext parent, int invokingState) {
			super(parent, invokingState);
		}
		@Override public int getRuleIndex() { return RULE_boolLit; }
	}

	public final BoolLitContext boolLit() throws RecognitionException {
		BoolLitContext _localctx = new BoolLitContext(_ctx, getState());
		enterRule(_localctx, 8, RULE_boolLit);
		int _la;
		try {
			enterOuterAlt(_localctx, 1);
			{
			setState(135);
			_la = _input.LA(1);
			if ( !(_la==T__35 || _la==T__36) ) {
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
		enterRule(_localctx, 10, RULE_tipo);
		int _la;
		try {
			enterOuterAlt(_localctx, 1);
			{
			setState(137);
			_la = _input.LA(1);
			if ( !((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__37) | (1L << T__38) | (1L << T__39))) != 0)) ) {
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
		enterRule(_localctx, 12, RULE_block);
		int _la;
		try {
			enterOuterAlt(_localctx, 1);
			{
			setState(139);
			match(T__40);
			setState(143);
			_errHandler.sync(this);
			_la = _input.LA(1);
			while ((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__0) | (1L << T__3) | (1L << T__5) | (1L << T__6) | (1L << T__10) | (1L << T__13) | (1L << T__14) | (1L << T__16) | (1L << T__17) | (1L << T__18) | (1L << T__19))) != 0) || _la==ID) {
				{
				{
				setState(140);
				instrucao();
				}
				}
				setState(145);
				_errHandler.sync(this);
				_la = _input.LA(1);
			}
			setState(146);
			match(T__41);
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
		enterRule(_localctx, 14, RULE_shapeBody);
		try {
			enterOuterAlt(_localctx, 1);
			{
			setState(148);
			match(T__40);
			setState(149);
			match(ID);
			setState(150);
			match(T__1);
			setState(151);
			expr(0);
			setState(152);
			match(T__2);
			setState(153);
			match(ID);
			setState(154);
			match(T__1);
			setState(155);
			expr(0);
			setState(156);
			match(T__2);
			setState(157);
			match(T__41);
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
		int _startState = 16;
		enterRecursionRule(_localctx, 16, RULE_expr, _p);
		int _la;
		try {
			int _alt;
			enterOuterAlt(_localctx, 1);
			{
			setState(186);
			_errHandler.sync(this);
			switch (_input.LA(1)) {
			case T__11:
				{
				_localctx = new ParentesesContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;

				setState(160);
				match(T__11);
				setState(161);
				expr(0);
				setState(162);
				match(T__12);
				}
				break;
			case T__42:
				{
				_localctx = new NegativoContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(164);
				match(T__42);
				setState(165);
				expr(15);
				}
				break;
			case T__43:
			case T__44:
			case T__45:
			case T__46:
				{
				_localctx = new FuncaoContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(166);
				_la = _input.LA(1);
				if ( !((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__43) | (1L << T__44) | (1L << T__45) | (1L << T__46))) != 0)) ) {
				_errHandler.recoverInline(this);
				}
				else {
					if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
					_errHandler.reportMatch(this);
					consume();
				}
				setState(167);
				match(T__11);
				setState(168);
				expr(0);
				setState(169);
				match(T__12);
				}
				break;
			case T__47:
				{
				_localctx = new PotenciaContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(171);
				match(T__47);
				setState(172);
				match(T__11);
				setState(173);
				expr(0);
				setState(174);
				match(T__48);
				setState(175);
				expr(0);
				setState(176);
				match(T__12);
				}
				break;
			case T__58:
				{
				_localctx = new NegacaoContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(178);
				match(T__58);
				setState(179);
				expr(9);
				}
				break;
			case T__61:
				{
				_localctx = new PiContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(180);
				match(T__61);
				}
				break;
			case INT:
				{
				_localctx = new InteiroContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(181);
				match(INT);
				}
				break;
			case FLOAT:
				{
				_localctx = new RealContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(182);
				match(FLOAT);
				}
				break;
			case STRING:
				{
				_localctx = new TextoContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(183);
				match(STRING);
				}
				break;
			case T__35:
			case T__36:
				{
				_localctx = new BooleanoContext(_localctx);
				_ctx = _localctx;
				_prevctx = _localctx;
				setState(184);
				_la = _input.LA(1);
				if ( !(_la==T__35 || _la==T__36) ) {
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
				setState(185);
				match(ID);
				}
				break;
			default:
				throw new NoViableAltException(this);
			}
			_ctx.stop = _input.LT(-1);
			setState(205);
			_errHandler.sync(this);
			_alt = getInterpreter().adaptivePredict(_input,10,_ctx);
			while ( _alt!=2 && _alt!=org.antlr.v4.runtime.atn.ATN.INVALID_ALT_NUMBER ) {
				if ( _alt==1 ) {
					if ( _parseListeners!=null ) triggerExitRuleEvent();
					_prevctx = _localctx;
					{
					setState(203);
					_errHandler.sync(this);
					switch ( getInterpreter().adaptivePredict(_input,9,_ctx) ) {
					case 1:
						{
						_localctx = new MultDivContext(new ExprContext(_parentctx, _parentState));
						pushNewRecursionContext(_localctx, _startState, RULE_expr);
						setState(188);
						if (!(precpred(_ctx, 12))) throw new FailedPredicateException(this, "precpred(_ctx, 12)");
						setState(189);
						((MultDivContext)_localctx).op = _input.LT(1);
						_la = _input.LA(1);
						if ( !(_la==T__49 || _la==T__50) ) {
							((MultDivContext)_localctx).op = (Token)_errHandler.recoverInline(this);
						}
						else {
							if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
							_errHandler.reportMatch(this);
							consume();
						}
						setState(190);
						expr(13);
						}
						break;
					case 2:
						{
						_localctx = new SomaSubContext(new ExprContext(_parentctx, _parentState));
						pushNewRecursionContext(_localctx, _startState, RULE_expr);
						setState(191);
						if (!(precpred(_ctx, 11))) throw new FailedPredicateException(this, "precpred(_ctx, 11)");
						setState(192);
						((SomaSubContext)_localctx).op = _input.LT(1);
						_la = _input.LA(1);
						if ( !(_la==T__42 || _la==T__51) ) {
							((SomaSubContext)_localctx).op = (Token)_errHandler.recoverInline(this);
						}
						else {
							if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
							_errHandler.reportMatch(this);
							consume();
						}
						setState(193);
						expr(12);
						}
						break;
					case 3:
						{
						_localctx = new ComparacaoContext(new ExprContext(_parentctx, _parentState));
						pushNewRecursionContext(_localctx, _startState, RULE_expr);
						setState(194);
						if (!(precpred(_ctx, 10))) throw new FailedPredicateException(this, "precpred(_ctx, 10)");
						setState(195);
						((ComparacaoContext)_localctx).op = _input.LT(1);
						_la = _input.LA(1);
						if ( !((((_la) & ~0x3f) == 0 && ((1L << _la) & ((1L << T__52) | (1L << T__53) | (1L << T__54) | (1L << T__55) | (1L << T__56) | (1L << T__57))) != 0)) ) {
							((ComparacaoContext)_localctx).op = (Token)_errHandler.recoverInline(this);
						}
						else {
							if ( _input.LA(1)==Token.EOF ) matchedEOF = true;
							_errHandler.reportMatch(this);
							consume();
						}
						setState(196);
						expr(11);
						}
						break;
					case 4:
						{
						_localctx = new ELogicoContext(new ExprContext(_parentctx, _parentState));
						pushNewRecursionContext(_localctx, _startState, RULE_expr);
						setState(197);
						if (!(precpred(_ctx, 8))) throw new FailedPredicateException(this, "precpred(_ctx, 8)");
						setState(198);
						match(T__59);
						setState(199);
						expr(9);
						}
						break;
					case 5:
						{
						_localctx = new OuLogicoContext(new ExprContext(_parentctx, _parentState));
						pushNewRecursionContext(_localctx, _startState, RULE_expr);
						setState(200);
						if (!(precpred(_ctx, 7))) throw new FailedPredicateException(this, "precpred(_ctx, 7)");
						setState(201);
						match(T__60);
						setState(202);
						expr(8);
						}
						break;
					}
					} 
				}
				setState(207);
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
		case 8:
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
		"\3\u608b\ua72a\u8133\ub9ed\u417c\u3be7\u7786\u5964\3F\u00d3\4\2\t\2\4"+
		"\3\t\3\4\4\t\4\4\5\t\5\4\6\t\6\4\7\t\7\4\b\t\b\4\t\t\t\4\n\t\n\3\2\7\2"+
		"\26\n\2\f\2\16\2\31\13\2\3\2\3\2\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3"+
		"\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\5\3.\n\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3"+
		"\3\3\3\3\3\3\3\3\3\5\3<\n\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3"+
		"\3\3\3\3\3\7\3K\n\3\f\3\16\3N\13\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3"+
		"\5\3Y\n\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3"+
		"\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\3\5\3u\n\3\3\4\3\4\3\4\3\4"+
		"\3\4\3\4\3\4\3\4\3\4\3\4\3\4\3\4\3\4\3\4\3\4\5\4\u0086\n\4\3\5\3\5\3\6"+
		"\3\6\3\7\3\7\3\b\3\b\7\b\u0090\n\b\f\b\16\b\u0093\13\b\3\b\3\b\3\t\3\t"+
		"\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\t\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3"+
		"\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n"+
		"\3\n\5\n\u00bd\n\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n\3\n"+
		"\3\n\3\n\7\n\u00ce\n\n\f\n\16\n\u00d1\13\n\3\n\2\3\22\13\2\4\6\b\n\f\16"+
		"\20\22\2\t\3\2\32%\3\2&\'\3\2(*\3\2.\61\3\2\64\65\4\2--\66\66\3\2\67<"+
		"\2\u00eb\2\27\3\2\2\2\4t\3\2\2\2\6\u0085\3\2\2\2\b\u0087\3\2\2\2\n\u0089"+
		"\3\2\2\2\f\u008b\3\2\2\2\16\u008d\3\2\2\2\20\u0096\3\2\2\2\22\u00bc\3"+
		"\2\2\2\24\26\5\4\3\2\25\24\3\2\2\2\26\31\3\2\2\2\27\25\3\2\2\2\27\30\3"+
		"\2\2\2\30\32\3\2\2\2\31\27\3\2\2\2\32\33\7\2\2\3\33\3\3\2\2\2\34\35\7"+
		"\3\2\2\35\36\5\f\7\2\36\37\7F\2\2\37 \7\4\2\2 !\5\22\n\2!\"\7\5\2\2\""+
		"u\3\2\2\2#$\7F\2\2$%\7\4\2\2%&\5\22\n\2&\'\7\5\2\2\'u\3\2\2\2()\7\6\2"+
		"\2)*\5\22\n\2*-\5\16\b\2+,\7\7\2\2,.\5\16\b\2-+\3\2\2\2-.\3\2\2\2.u\3"+
		"\2\2\2/\60\7\b\2\2\60\61\5\22\n\2\61\62\5\16\b\2\62u\3\2\2\2\63\64\7\t"+
		"\2\2\64\65\7F\2\2\65\66\7\n\2\2\66\67\5\22\n\2\678\7\13\2\28;\5\22\n\2"+
		"9:\7\f\2\2:<\5\22\n\2;9\3\2\2\2;<\3\2\2\2<=\3\2\2\2=>\5\16\b\2>u\3\2\2"+
		"\2?@\7\r\2\2@A\7F\2\2AB\7\16\2\2BC\7F\2\2CD\7\17\2\2Du\5\20\t\2EF\7\20"+
		"\2\2FG\7\16\2\2GH\5\22\n\2HL\7\17\2\2IK\5\6\4\2JI\3\2\2\2KN\3\2\2\2LJ"+
		"\3\2\2\2LM\3\2\2\2MO\3\2\2\2NL\3\2\2\2OP\7\5\2\2Pu\3\2\2\2QR\7\21\2\2"+
		"RX\7F\2\2ST\7\n\2\2TU\5\22\n\2UV\7\13\2\2VW\5\22\n\2WY\3\2\2\2XS\3\2\2"+
		"\2XY\3\2\2\2YZ\3\2\2\2Z[\7\22\2\2[\\\7\16\2\2\\]\5\22\n\2]^\7\17\2\2^"+
		"_\7\5\2\2_u\3\2\2\2`a\7\23\2\2ab\5\b\5\2bc\7\5\2\2cu\3\2\2\2de\7\24\2"+
		"\2ef\5\n\6\2fg\7\5\2\2gu\3\2\2\2hi\7\25\2\2ij\7\16\2\2jk\5\22\n\2kl\7"+
		"\17\2\2lm\7\5\2\2mu\3\2\2\2no\7\26\2\2op\7\16\2\2pq\5\22\n\2qr\7\17\2"+
		"\2rs\7\5\2\2su\3\2\2\2t\34\3\2\2\2t#\3\2\2\2t(\3\2\2\2t/\3\2\2\2t\63\3"+
		"\2\2\2t?\3\2\2\2tE\3\2\2\2tQ\3\2\2\2t`\3\2\2\2td\3\2\2\2th\3\2\2\2tn\3"+
		"\2\2\2u\5\3\2\2\2vw\7\27\2\2wx\7\16\2\2xy\5\22\n\2yz\7\17\2\2z\u0086\3"+
		"\2\2\2{|\7\30\2\2|}\7\16\2\2}~\5\22\n\2~\177\7\17\2\2\177\u0086\3\2\2"+
		"\2\u0080\u0081\7\31\2\2\u0081\u0082\7\16\2\2\u0082\u0083\5\22\n\2\u0083"+
		"\u0084\7\17\2\2\u0084\u0086\3\2\2\2\u0085v\3\2\2\2\u0085{\3\2\2\2\u0085"+
		"\u0080\3\2\2\2\u0086\7\3\2\2\2\u0087\u0088\t\2\2\2\u0088\t\3\2\2\2\u0089"+
		"\u008a\t\3\2\2\u008a\13\3\2\2\2\u008b\u008c\t\4\2\2\u008c\r\3\2\2\2\u008d"+
		"\u0091\7+\2\2\u008e\u0090\5\4\3\2\u008f\u008e\3\2\2\2\u0090\u0093\3\2"+
		"\2\2\u0091\u008f\3\2\2\2\u0091\u0092\3\2\2\2\u0092\u0094\3\2\2\2\u0093"+
		"\u0091\3\2\2\2\u0094\u0095\7,\2\2\u0095\17\3\2\2\2\u0096\u0097\7+\2\2"+
		"\u0097\u0098\7F\2\2\u0098\u0099\7\4\2\2\u0099\u009a\5\22\n\2\u009a\u009b"+
		"\7\5\2\2\u009b\u009c\7F\2\2\u009c\u009d\7\4\2\2\u009d\u009e\5\22\n\2\u009e"+
		"\u009f\7\5\2\2\u009f\u00a0\7,\2\2\u00a0\21\3\2\2\2\u00a1\u00a2\b\n\1\2"+
		"\u00a2\u00a3\7\16\2\2\u00a3\u00a4\5\22\n\2\u00a4\u00a5\7\17\2\2\u00a5"+
		"\u00bd\3\2\2\2\u00a6\u00a7\7-\2\2\u00a7\u00bd\5\22\n\21\u00a8\u00a9\t"+
		"\5\2\2\u00a9\u00aa\7\16\2\2\u00aa\u00ab\5\22\n\2\u00ab\u00ac\7\17\2\2"+
		"\u00ac\u00bd\3\2\2\2\u00ad\u00ae\7\62\2\2\u00ae\u00af\7\16\2\2\u00af\u00b0"+
		"\5\22\n\2\u00b0\u00b1\7\63\2\2\u00b1\u00b2\5\22\n\2\u00b2\u00b3\7\17\2"+
		"\2\u00b3\u00bd\3\2\2\2\u00b4\u00b5\7=\2\2\u00b5\u00bd\5\22\n\13\u00b6"+
		"\u00bd\7@\2\2\u00b7\u00bd\7C\2\2\u00b8\u00bd\7D\2\2\u00b9\u00bd\7E\2\2"+
		"\u00ba\u00bd\t\3\2\2\u00bb\u00bd\7F\2\2\u00bc\u00a1\3\2\2\2\u00bc\u00a6"+
		"\3\2\2\2\u00bc\u00a8\3\2\2\2\u00bc\u00ad\3\2\2\2\u00bc\u00b4\3\2\2\2\u00bc"+
		"\u00b6\3\2\2\2\u00bc\u00b7\3\2\2\2\u00bc\u00b8\3\2\2\2\u00bc\u00b9\3\2"+
		"\2\2\u00bc\u00ba\3\2\2\2\u00bc\u00bb\3\2\2\2\u00bd\u00cf\3\2\2\2\u00be"+
		"\u00bf\f\16\2\2\u00bf\u00c0\t\6\2\2\u00c0\u00ce\5\22\n\17\u00c1\u00c2"+
		"\f\r\2\2\u00c2\u00c3\t\7\2\2\u00c3\u00ce\5\22\n\16\u00c4\u00c5\f\f\2\2"+
		"\u00c5\u00c6\t\b\2\2\u00c6\u00ce\5\22\n\r\u00c7\u00c8\f\n\2\2\u00c8\u00c9"+
		"\7>\2\2\u00c9\u00ce\5\22\n\13\u00ca\u00cb\f\t\2\2\u00cb\u00cc\7?\2\2\u00cc"+
		"\u00ce\5\22\n\n\u00cd\u00be\3\2\2\2\u00cd\u00c1\3\2\2\2\u00cd\u00c4\3"+
		"\2\2\2\u00cd\u00c7\3\2\2\2\u00cd\u00ca\3\2\2\2\u00ce\u00d1\3\2\2\2\u00cf"+
		"\u00cd\3\2\2\2\u00cf\u00d0\3\2\2\2\u00d0\23\3\2\2\2\u00d1\u00cf\3\2\2"+
		"\2\r\27-;LXt\u0085\u0091\u00bc\u00cd\u00cf";
	public static final ATN _ATN =
		new ATNDeserializer().deserialize(_serializedATN.toCharArray());
	static {
		_decisionToDFA = new DFA[_ATN.getNumberOfDecisions()];
		for (int i = 0; i < _ATN.getNumberOfDecisions(); i++) {
			_decisionToDFA[i] = new DFA(_ATN.getDecisionState(i), i);
		}
	}
}