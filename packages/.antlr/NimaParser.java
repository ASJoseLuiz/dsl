// Generated from c:/Users/JoseLuiz/go/simlab/packages/Nima.g4 by ANTLR 4.13.1
import org.antlr.v4.runtime.atn.*;
import org.antlr.v4.runtime.dfa.DFA;
import org.antlr.v4.runtime.*;
import org.antlr.v4.runtime.misc.*;
import org.antlr.v4.runtime.tree.*;
import java.util.List;
import java.util.Iterator;
import java.util.ArrayList;

@SuppressWarnings({"all", "warnings", "unchecked", "unused", "cast", "CheckReturnValue"})
public class NimaParser extends Parser {
	static { RuntimeMetaData.checkVersion("4.13.1", RuntimeMetaData.VERSION); }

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

	@SuppressWarnings("CheckReturnValue")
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
			while ((((_la) & ~0x3f) == 0 && ((1L << _la) & 36028797019932882L) != 0)) {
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

	@SuppressWarnings("CheckReturnValue")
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
	@SuppressWarnings("CheckReturnValue")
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
	@SuppressWarnings("CheckReturnValue")
	public static class MaxVelocityContext extends InstrucaoContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public MaxVelocityContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
	public static class EnquantoContext extends InstrucaoContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public BlockContext block() {
			return getRuleContext(BlockContext.class,0);
		}
		public EnquantoContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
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
	@SuppressWarnings("CheckReturnValue")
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
	@SuppressWarnings("CheckReturnValue")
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
	@SuppressWarnings("CheckReturnValue")
	public static class BounceContext extends InstrucaoContext {
		public BoolLitContext boolLit() {
			return getRuleContext(BoolLitContext.class,0);
		}
		public BounceContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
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
	@SuppressWarnings("CheckReturnValue")
	public static class AtribuicaoContext extends InstrucaoContext {
		public TerminalNode ID() { return getToken(NimaParser.ID, 0); }
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public AtribuicaoContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
	public static class WaitContext extends InstrucaoContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public WaitContext(InstrucaoContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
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
				while ((((_la) & ~0x3f) == 0 && ((1L << _la) & 7340032L) != 0)) {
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

	@SuppressWarnings("CheckReturnValue")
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

	@SuppressWarnings("CheckReturnValue")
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

	@SuppressWarnings("CheckReturnValue")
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
			if ( !((((_la) & ~0x3f) == 0 && ((1L << _la) & 234881024L) != 0)) ) {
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

	@SuppressWarnings("CheckReturnValue")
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
			while ((((_la) & ~0x3f) == 0 && ((1L << _la) & 36028797019932882L) != 0)) {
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

	@SuppressWarnings("CheckReturnValue")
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

	@SuppressWarnings("CheckReturnValue")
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
	@SuppressWarnings("CheckReturnValue")
	public static class VariavelContext extends ExprContext {
		public TerminalNode ID() { return getToken(NimaParser.ID, 0); }
		public VariavelContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
	public static class ParentesesContext extends ExprContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public ParentesesContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
	public static class FuncaoContext extends ExprContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public FuncaoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
	public static class OuLogicoContext extends ExprContext {
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public OuLogicoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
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
	@SuppressWarnings("CheckReturnValue")
	public static class BooleanoContext extends ExprContext {
		public BooleanoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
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
	@SuppressWarnings("CheckReturnValue")
	public static class TextoContext extends ExprContext {
		public TerminalNode STRING() { return getToken(NimaParser.STRING, 0); }
		public TextoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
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
	@SuppressWarnings("CheckReturnValue")
	public static class NegacaoContext extends ExprContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public NegacaoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
	public static class RealContext extends ExprContext {
		public TerminalNode FLOAT() { return getToken(NimaParser.FLOAT, 0); }
		public RealContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
	public static class PiContext extends ExprContext {
		public PiContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
	public static class PotenciaContext extends ExprContext {
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public PotenciaContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
	public static class ELogicoContext extends ExprContext {
		public List<ExprContext> expr() {
			return getRuleContexts(ExprContext.class);
		}
		public ExprContext expr(int i) {
			return getRuleContext(ExprContext.class,i);
		}
		public ELogicoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
	public static class NegativoContext extends ExprContext {
		public ExprContext expr() {
			return getRuleContext(ExprContext.class,0);
		}
		public NegativoContext(ExprContext ctx) { copyFrom(ctx); }
	}
	@SuppressWarnings("CheckReturnValue")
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
				if ( !((((_la) & ~0x3f) == 0 && ((1L << _la) & 32212254720L) != 0)) ) {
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
						if ( !((((_la) & ~0x3f) == 0 && ((1L << _la) & 69269232549888L) != 0)) ) {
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
		"\u0004\u00017\u00c9\u0002\u0000\u0007\u0000\u0002\u0001\u0007\u0001\u0002"+
		"\u0002\u0007\u0002\u0002\u0003\u0007\u0003\u0002\u0004\u0007\u0004\u0002"+
		"\u0005\u0007\u0005\u0002\u0006\u0007\u0006\u0002\u0007\u0007\u0007\u0001"+
		"\u0000\u0005\u0000\u0012\b\u0000\n\u0000\f\u0000\u0015\t\u0000\u0001\u0000"+
		"\u0001\u0000\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0003\u0001*\b\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0001\u0001\u0001\u0001\u0003\u00018\b\u0001\u0001\u0001\u0001\u0001"+
		"\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0005\u0001"+
		"G\b\u0001\n\u0001\f\u0001J\t\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0003\u0001U\b\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001\u0001"+
		"\u0003\u0001m\b\u0001\u0001\u0002\u0001\u0002\u0001\u0002\u0001\u0002"+
		"\u0001\u0002\u0001\u0002\u0001\u0002\u0001\u0002\u0001\u0002\u0001\u0002"+
		"\u0001\u0002\u0001\u0002\u0001\u0002\u0001\u0002\u0001\u0002\u0003\u0002"+
		"~\b\u0002\u0001\u0003\u0001\u0003\u0001\u0004\u0001\u0004\u0001\u0005"+
		"\u0001\u0005\u0005\u0005\u0086\b\u0005\n\u0005\f\u0005\u0089\t\u0005\u0001"+
		"\u0005\u0001\u0005\u0001\u0006\u0001\u0006\u0001\u0006\u0001\u0006\u0001"+
		"\u0006\u0001\u0006\u0001\u0006\u0001\u0006\u0001\u0006\u0001\u0006\u0001"+
		"\u0006\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001"+
		"\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001"+
		"\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001"+
		"\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001"+
		"\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0003\u0007\u00b3\b\u0007\u0001"+
		"\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001"+
		"\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001\u0007\u0001"+
		"\u0007\u0001\u0007\u0001\u0007\u0005\u0007\u00c4\b\u0007\n\u0007\f\u0007"+
		"\u00c7\t\u0007\u0001\u0007\u0000\u0001\u000e\b\u0000\u0002\u0004\u0006"+
		"\b\n\f\u000e\u0000\u0006\u0001\u0000\u0017\u0018\u0001\u0000\u0019\u001b"+
		"\u0001\u0000\u001f\"\u0001\u0000%&\u0002\u0000\u001e\u001e\'\'\u0001\u0000"+
		"(-\u00e1\u0000\u0013\u0001\u0000\u0000\u0000\u0002l\u0001\u0000\u0000"+
		"\u0000\u0004}\u0001\u0000\u0000\u0000\u0006\u007f\u0001\u0000\u0000\u0000"+
		"\b\u0081\u0001\u0000\u0000\u0000\n\u0083\u0001\u0000\u0000\u0000\f\u008c"+
		"\u0001\u0000\u0000\u0000\u000e\u00b2\u0001\u0000\u0000\u0000\u0010\u0012"+
		"\u0003\u0002\u0001\u0000\u0011\u0010\u0001\u0000\u0000\u0000\u0012\u0015"+
		"\u0001\u0000\u0000\u0000\u0013\u0011\u0001\u0000\u0000\u0000\u0013\u0014"+
		"\u0001\u0000\u0000\u0000\u0014\u0016\u0001\u0000\u0000\u0000\u0015\u0013"+
		"\u0001\u0000\u0000\u0000\u0016\u0017\u0005\u0000\u0000\u0001\u0017\u0001"+
		"\u0001\u0000\u0000\u0000\u0018\u0019\u0005\u0001\u0000\u0000\u0019\u001a"+
		"\u0003\b\u0004\u0000\u001a\u001b\u00057\u0000\u0000\u001b\u001c\u0005"+
		"\u0002\u0000\u0000\u001c\u001d\u0003\u000e\u0007\u0000\u001d\u001e\u0005"+
		"\u0003\u0000\u0000\u001em\u0001\u0000\u0000\u0000\u001f \u00057\u0000"+
		"\u0000 !\u0005\u0002\u0000\u0000!\"\u0003\u000e\u0007\u0000\"#\u0005\u0003"+
		"\u0000\u0000#m\u0001\u0000\u0000\u0000$%\u0005\u0004\u0000\u0000%&\u0003"+
		"\u000e\u0007\u0000&)\u0003\n\u0005\u0000\'(\u0005\u0005\u0000\u0000(*"+
		"\u0003\n\u0005\u0000)\'\u0001\u0000\u0000\u0000)*\u0001\u0000\u0000\u0000"+
		"*m\u0001\u0000\u0000\u0000+,\u0005\u0006\u0000\u0000,-\u0003\u000e\u0007"+
		"\u0000-.\u0003\n\u0005\u0000.m\u0001\u0000\u0000\u0000/0\u0005\u0007\u0000"+
		"\u000001\u00057\u0000\u000012\u0005\b\u0000\u000023\u0003\u000e\u0007"+
		"\u000034\u0005\t\u0000\u000047\u0003\u000e\u0007\u000056\u0005\n\u0000"+
		"\u000068\u0003\u000e\u0007\u000075\u0001\u0000\u0000\u000078\u0001\u0000"+
		"\u0000\u000089\u0001\u0000\u0000\u00009:\u0003\n\u0005\u0000:m\u0001\u0000"+
		"\u0000\u0000;<\u0005\u000b\u0000\u0000<=\u00057\u0000\u0000=>\u0005\f"+
		"\u0000\u0000>?\u00057\u0000\u0000?@\u0005\r\u0000\u0000@m\u0003\f\u0006"+
		"\u0000AB\u0005\u000e\u0000\u0000BC\u0005\f\u0000\u0000CD\u0003\u000e\u0007"+
		"\u0000DH\u0005\r\u0000\u0000EG\u0003\u0004\u0002\u0000FE\u0001\u0000\u0000"+
		"\u0000GJ\u0001\u0000\u0000\u0000HF\u0001\u0000\u0000\u0000HI\u0001\u0000"+
		"\u0000\u0000IK\u0001\u0000\u0000\u0000JH\u0001\u0000\u0000\u0000KL\u0005"+
		"\u0003\u0000\u0000Lm\u0001\u0000\u0000\u0000MN\u0005\u000f\u0000\u0000"+
		"NT\u00057\u0000\u0000OP\u0005\b\u0000\u0000PQ\u0003\u000e\u0007\u0000"+
		"QR\u0005\t\u0000\u0000RS\u0003\u000e\u0007\u0000SU\u0001\u0000\u0000\u0000"+
		"TO\u0001\u0000\u0000\u0000TU\u0001\u0000\u0000\u0000UV\u0001\u0000\u0000"+
		"\u0000VW\u0005\u0010\u0000\u0000WX\u0005\f\u0000\u0000XY\u0003\u000e\u0007"+
		"\u0000YZ\u0005\r\u0000\u0000Z[\u0005\u0003\u0000\u0000[m\u0001\u0000\u0000"+
		"\u0000\\]\u0005\u0011\u0000\u0000]^\u0003\u0006\u0003\u0000^_\u0005\u0003"+
		"\u0000\u0000_m\u0001\u0000\u0000\u0000`a\u0005\u0012\u0000\u0000ab\u0005"+
		"\f\u0000\u0000bc\u0003\u000e\u0007\u0000cd\u0005\r\u0000\u0000de\u0005"+
		"\u0003\u0000\u0000em\u0001\u0000\u0000\u0000fg\u0005\u0013\u0000\u0000"+
		"gh\u0005\f\u0000\u0000hi\u0003\u000e\u0007\u0000ij\u0005\r\u0000\u0000"+
		"jk\u0005\u0003\u0000\u0000km\u0001\u0000\u0000\u0000l\u0018\u0001\u0000"+
		"\u0000\u0000l\u001f\u0001\u0000\u0000\u0000l$\u0001\u0000\u0000\u0000"+
		"l+\u0001\u0000\u0000\u0000l/\u0001\u0000\u0000\u0000l;\u0001\u0000\u0000"+
		"\u0000lA\u0001\u0000\u0000\u0000lM\u0001\u0000\u0000\u0000l\\\u0001\u0000"+
		"\u0000\u0000l`\u0001\u0000\u0000\u0000lf\u0001\u0000\u0000\u0000m\u0003"+
		"\u0001\u0000\u0000\u0000no\u0005\u0014\u0000\u0000op\u0005\f\u0000\u0000"+
		"pq\u0003\u000e\u0007\u0000qr\u0005\r\u0000\u0000r~\u0001\u0000\u0000\u0000"+
		"st\u0005\u0015\u0000\u0000tu\u0005\f\u0000\u0000uv\u0003\u000e\u0007\u0000"+
		"vw\u0005\r\u0000\u0000w~\u0001\u0000\u0000\u0000xy\u0005\u0016\u0000\u0000"+
		"yz\u0005\f\u0000\u0000z{\u0003\u000e\u0007\u0000{|\u0005\r\u0000\u0000"+
		"|~\u0001\u0000\u0000\u0000}n\u0001\u0000\u0000\u0000}s\u0001\u0000\u0000"+
		"\u0000}x\u0001\u0000\u0000\u0000~\u0005\u0001\u0000\u0000\u0000\u007f"+
		"\u0080\u0007\u0000\u0000\u0000\u0080\u0007\u0001\u0000\u0000\u0000\u0081"+
		"\u0082\u0007\u0001\u0000\u0000\u0082\t\u0001\u0000\u0000\u0000\u0083\u0087"+
		"\u0005\u001c\u0000\u0000\u0084\u0086\u0003\u0002\u0001\u0000\u0085\u0084"+
		"\u0001\u0000\u0000\u0000\u0086\u0089\u0001\u0000\u0000\u0000\u0087\u0085"+
		"\u0001\u0000\u0000\u0000\u0087\u0088\u0001\u0000\u0000\u0000\u0088\u008a"+
		"\u0001\u0000\u0000\u0000\u0089\u0087\u0001\u0000\u0000\u0000\u008a\u008b"+
		"\u0005\u001d\u0000\u0000\u008b\u000b\u0001\u0000\u0000\u0000\u008c\u008d"+
		"\u0005\u001c\u0000\u0000\u008d\u008e\u00057\u0000\u0000\u008e\u008f\u0005"+
		"\u0002\u0000\u0000\u008f\u0090\u0003\u000e\u0007\u0000\u0090\u0091\u0005"+
		"\u0003\u0000\u0000\u0091\u0092\u00057\u0000\u0000\u0092\u0093\u0005\u0002"+
		"\u0000\u0000\u0093\u0094\u0003\u000e\u0007\u0000\u0094\u0095\u0005\u0003"+
		"\u0000\u0000\u0095\u0096\u0005\u001d\u0000\u0000\u0096\r\u0001\u0000\u0000"+
		"\u0000\u0097\u0098\u0006\u0007\uffff\uffff\u0000\u0098\u0099\u0005\f\u0000"+
		"\u0000\u0099\u009a\u0003\u000e\u0007\u0000\u009a\u009b\u0005\r\u0000\u0000"+
		"\u009b\u00b3\u0001\u0000\u0000\u0000\u009c\u009d\u0005\u001e\u0000\u0000"+
		"\u009d\u00b3\u0003\u000e\u0007\u000f\u009e\u009f\u0007\u0002\u0000\u0000"+
		"\u009f\u00a0\u0005\f\u0000\u0000\u00a0\u00a1\u0003\u000e\u0007\u0000\u00a1"+
		"\u00a2\u0005\r\u0000\u0000\u00a2\u00b3\u0001\u0000\u0000\u0000\u00a3\u00a4"+
		"\u0005#\u0000\u0000\u00a4\u00a5\u0005\f\u0000\u0000\u00a5\u00a6\u0003"+
		"\u000e\u0007\u0000\u00a6\u00a7\u0005$\u0000\u0000\u00a7\u00a8\u0003\u000e"+
		"\u0007\u0000\u00a8\u00a9\u0005\r\u0000\u0000\u00a9\u00b3\u0001\u0000\u0000"+
		"\u0000\u00aa\u00ab\u0005.\u0000\u0000\u00ab\u00b3\u0003\u000e\u0007\t"+
		"\u00ac\u00b3\u00051\u0000\u0000\u00ad\u00b3\u00054\u0000\u0000\u00ae\u00b3"+
		"\u00055\u0000\u0000\u00af\u00b3\u00056\u0000\u0000\u00b0\u00b3\u0007\u0000"+
		"\u0000\u0000\u00b1\u00b3\u00057\u0000\u0000\u00b2\u0097\u0001\u0000\u0000"+
		"\u0000\u00b2\u009c\u0001\u0000\u0000\u0000\u00b2\u009e\u0001\u0000\u0000"+
		"\u0000\u00b2\u00a3\u0001\u0000\u0000\u0000\u00b2\u00aa\u0001\u0000\u0000"+
		"\u0000\u00b2\u00ac\u0001\u0000\u0000\u0000\u00b2\u00ad\u0001\u0000\u0000"+
		"\u0000\u00b2\u00ae\u0001\u0000\u0000\u0000\u00b2\u00af\u0001\u0000\u0000"+
		"\u0000\u00b2\u00b0\u0001\u0000\u0000\u0000\u00b2\u00b1\u0001\u0000\u0000"+
		"\u0000\u00b3\u00c5\u0001\u0000\u0000\u0000\u00b4\u00b5\n\f\u0000\u0000"+
		"\u00b5\u00b6\u0007\u0003\u0000\u0000\u00b6\u00c4\u0003\u000e\u0007\r\u00b7"+
		"\u00b8\n\u000b\u0000\u0000\u00b8\u00b9\u0007\u0004\u0000\u0000\u00b9\u00c4"+
		"\u0003\u000e\u0007\f\u00ba\u00bb\n\n\u0000\u0000\u00bb\u00bc\u0007\u0005"+
		"\u0000\u0000\u00bc\u00c4\u0003\u000e\u0007\u000b\u00bd\u00be\n\b\u0000"+
		"\u0000\u00be\u00bf\u0005/\u0000\u0000\u00bf\u00c4\u0003\u000e\u0007\t"+
		"\u00c0\u00c1\n\u0007\u0000\u0000\u00c1\u00c2\u00050\u0000\u0000\u00c2"+
		"\u00c4\u0003\u000e\u0007\b\u00c3\u00b4\u0001\u0000\u0000\u0000\u00c3\u00b7"+
		"\u0001\u0000\u0000\u0000\u00c3\u00ba\u0001\u0000\u0000\u0000\u00c3\u00bd"+
		"\u0001\u0000\u0000\u0000\u00c3\u00c0\u0001\u0000\u0000\u0000\u00c4\u00c7"+
		"\u0001\u0000\u0000\u0000\u00c5\u00c3\u0001\u0000\u0000\u0000\u00c5\u00c6"+
		"\u0001\u0000\u0000\u0000\u00c6\u000f\u0001\u0000\u0000\u0000\u00c7\u00c5"+
		"\u0001\u0000\u0000\u0000\u000b\u0013)7HTl}\u0087\u00b2\u00c3\u00c5";
	public static final ATN _ATN =
		new ATNDeserializer().deserialize(_serializedATN.toCharArray());
	static {
		_decisionToDFA = new DFA[_ATN.getNumberOfDecisions()];
		for (int i = 0; i < _ATN.getNumberOfDecisions(); i++) {
			_decisionToDFA[i] = new DFA(_ATN.getDecisionState(i), i);
		}
	}
}