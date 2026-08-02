grammar Nima;

programa: instrucao* EOF;

instrucao
    : 'let' tipo ID '=' expr ';'                           # Declaracao
    | ID '=' expr ';'                                      # Atribuicao
    | 'if' expr block ('else' block)?                      # SeSenao
    | 'while' expr block                                   # Enquanto
    | 'for' ID 'from' expr 'to' expr ('step' expr)? block  # ParaIntervalo
    | 'shape' ID '(' ID ')' shapeBody                      # DeclaracaoShape
    | 'spawn' '(' expr ')' spawnOption* ';'                # Spawn
    | 'converge' ID
        ('from' expr 'to' expr)?
        'strength' '(' expr ')' ';'                        # Converge
    | 'color' cor ';'                                      # Color
    | 'bounce' boolLit ';'                                 # Bounce
    | 'maxVelocity' '(' expr ')' ';'                       # MaxVelocity
    | 'wait' '(' expr ')' ';'                              # Wait
    ;

spawnOption
    : 'radius' '(' expr ')'
    | 'velocity' '(' expr ')'
    | 'acceleration' '(' expr ')'
    ;

cor
    : 'red' | 'blue' | 'purple' | 'white' | 'green' | 'yellow' | 'orange'
    | 'black' | 'cyan' | 'magenta' | 'pink' | 'gray'
    ;

boolLit
    : 'true' | 'false'
    ;

tipo
    : 'int'
    | 'float'
    | 'string'
    ;

block
    : '{' instrucao* '}'
    ;

shapeBody
    : '{'
        ID '=' expr ';'
        ID '=' expr ';'
      '}'
    ;

expr
    : '(' expr ')'                              # Parenteses
    | '-' expr                                  # Negativo
    | ('sin'|'cos'|'sqrt'|'abs') '(' expr ')'   # Funcao
    | 'pow' '(' expr ',' expr ')'               # Potencia
    | expr op=('*'|'/') expr                    # MultDiv
    | expr op=('+'|'-') expr                    # SomaSub
    | expr op=('<'|'>'|'=='|'!='|'>='|'<=') expr# Comparacao
    | 'not' expr                                # Negacao
    | expr 'and' expr                           # ELogico
    | expr 'or' expr                            # OuLogico
    | 'pi'                                      # Pi
    | INT                                       # Inteiro
    | FLOAT                                     # Real
    | STRING                                    # Texto
    | ('true'|'false')                          # Booleano
    | ID                                        # Variavel
    ;

WS      : [ \r\n\t]+ -> skip;
COMMENT : '--' ~[\r\n]* -> skip;

INT     : [0-9]+;
FLOAT   : [0-9]+ '.' [0-9]+;
STRING  : '"' (~["\r\n])* '"';
ID      : [a-zA-Z_] [a-zA-Z0-9_]*;