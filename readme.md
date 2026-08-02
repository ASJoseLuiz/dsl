# Nima

Nima é uma linguagem de domínio específico (DSL) para criação de animações baseadas em partículas. O usuário define curvas paramétricas (`shape`) e controla o comportamento das partículas com comandos como `spawn`, `converge`, `color`, `bounce`, `maxVelocity` e `wait`.

O compilador realiza análise léxica, sintática e semântica (com tabela de símbolos e checagem de tipos), gera uma AST e a interpreta para pilotar um motor de simulação em tempo real, visualizado em um servidor web local.

## Requisitos

- Go 1.26+
- (Opcional) [ANTLR4](https://www.antlr.org/) — só necessário se você quiser alterar `Nima.g4` e regerar o parser. O parser já vem gerado em `packages/parser`.

## Como rodar

```bash
go run cmd/main.go teste.nima
```

Se o programa passar pelas análises léxica, sintática e semântica sem erros, o terminal exibe `✓ Programa válido.` e um servidor sobe em `http://localhost:9090`, onde a animação pode ser acompanhada em tempo real.

Erros são reportados no terminal com linha e coluna, agrupados por fase (léxicos, sintáticos ou semânticos), e a execução para no primeiro grupo de erros encontrado.

## Gramática

```antlr
programa: instrucao* EOF;

instrucao
    : 'let' tipo ID '=' expr ';'                           # Declaracao
    | ID '=' expr ';'                                      # Atribuicao
    | 'if' expr block ('else' block)?                      # SeSenao
    | 'while' expr block                                   # Enquanto
    | 'for' ID 'from' expr 'to' expr ('step' expr)? block  # ParaIntervalo
    | 'shape' ID '(' ID ')' shapeBody                      # DeclaracaoShape
    | 'spawn' '(' expr ')' spawnOption* ';'                # Spawn
    | 'converge' ID ('from' expr 'to' expr)? 'strength' '(' expr ')' ';' # Converge
    | 'color' cor ';'                                      # Color
    | 'bounce' boolLit ';'                                 # Bounce
    | 'maxVelocity' '(' expr ')' ';'                       # MaxVelocity
    | 'wait' '(' expr ')' ';'                               # Wait
    ;

tipo: 'int' | 'float' | 'string';
```

A gramática completa está em [`packages/Nima.g4`](packages/Nima.g4).

### Tipos

`int`, `float` e `string`. Operações aritméticas exigem operandos numéricos (`int`/`float`, com promoção automática para `float`); `string` não participa de aritmética.

### Estruturas de controle

- `if expr { ... } else { ... }`
- `while expr { ... }`
- `for ID from expr to expr step expr { ... }` — `step` é opcional

### Comandos de domínio

| Comando | O que faz |
|---|---|
| `shape ID(param) { x = ...; y = ...; }` | Define uma curva paramétrica que as partículas podem seguir |
| `spawn(n) radius(...) velocity(...) acceleration(...)` | Cria `n` partículas, com opções de raio, velocidade e aceleração iniciais |
| `converge ID [from ... to ...] strength(...)` | Faz as partículas convergirem para uma `shape`, com força configurável |
| `color <nome>` | Define a cor das partículas (`red`, `blue`, `green`, ...) |
| `bounce true/false` | Ativa/desativa colisão com as bordas |
| `maxVelocity(n)` | Limita a velocidade máxima das partículas |
| `wait(n)` | Pausa a simulação por `n` segundos antes da próxima instrução |

## Exemplo

```nima
let int n = 200;

shape heart(t) {
    x = 500 + 15 * (16 * pow(sin(t), 3));
    y = 400 - 15 * (13 * cos(t) - 5 * cos(2 * t) - 2 * cos(3 * t) - cos(4 * t));
}

color pink;
maxVelocity(50);
bounce true;

spawn(n) radius(40) velocity(80) acceleration(20);
converge heart strength(70);
wait(1);
```

## Estrutura do projeto

```
cmd/            ponto de entrada (main.go)
packages/       gramática ANTLR, parser gerado e analisador semântico
engine/         interpretador da AST e motor de simulação
internal/       tipos de apoio (vetor 2D, partícula, cores, espaço)
web/            servidor e visualização da animação no navegador
```