# const-iota-go

Projeto de estudo da linguagem **Go**, focado em dois recursos que costumam
confundir quem está aprendendo: a palavra-chave `const` e o contador
automático `iota`.

O objetivo foi entender cada conceito a fundo e escrever exemplos
executáveis que demonstrem o comportamento de cada um.

## Estrutura

Cada parte é um programa Go independente, em sua própria pasta, executável
isoladamente com `go run`:

- `parte1-const/` — regras de uso de `const` e por que ela só aceita
  valores conhecidos em tempo de compilação.
- `parte2-typed-untyped/` — diferença entre constantes tipadas e
  constantes sem tipo (untyped), e como a flexibilidade das untyped
  reduz conversões manuais.
- `parte3-iota/` — `iota` como contador automático dentro de um bloco
  `const`, e a regra de repetição da expressão da linha anterior.
- `parte4-pular-valores/` — uso de `_` para descartar valores do iota,
  reset do contador por bloco e aplicação prática em tamanhos de byte
  (KB, MB, GB).
- `parte5-bitmask/` — padrão `1 << iota` para criar flags combináveis
  com `|` (OR bit a bit) e consultáveis com `&` (AND bit a bit).

## O que o projeto demonstra

- Constantes em tempo de compilação e o porquê de algumas expressões serem
  proibidas em `const`;
- Diferença entre constantes tipadas e sem tipo, e quando preferir cada uma;
- `iota` como contador local ao bloco `const`, com a regra de repetição
  implícita da expressão;
- Uso do identificador em branco `_` para pular valores do iota;
- Aplicação de bit shift (`1 << iota`) para gerar potências de dois e
  flags de bitmask;
- Operadores bit a bit `|` (OR) e `&` (AND) para combinar e consultar
  permissões;
- Definição de tipos nomeados sobre `int` (`type Permissao int`,
  `type Status int`) como base idiomática para enums em Go.

## Como executar

Pré-requisito: ter o [Go instalado](https://go.dev/doc/install).

```bash
git clone https://github.com/jpzanalista/const-iota-go.git
cd const-iota-go
go run ./parte1-const/
go run ./parte2-typed-untyped/
go run ./parte3-iota/
go run ./parte4-pular-valores/
go run ./parte5-bitmask/
```

## O que foi aprendido

- A diferença prática entre tempo de compilação e tempo de execução em Go;
- O sistema de constantes do Go: tipadas, sem tipo e como o compilador
  infere o tipo conforme o contexto;
- O comportamento de `iota` dentro de blocos `const` — local ao bloco,
  incrementado por linha, com expressão repetida implicitamente;
- Como combinar `iota` com bit shift para gerar flags de permissão sem
  colisão, padrão clássico do mundo Unix.
