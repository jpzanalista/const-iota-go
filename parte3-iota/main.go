// Parte 3: iota — contador automático no bloco const
//
// Dentro de um bloco const(...), iota começa em 0 na primeira linha e
// aumenta de 1 a cada linha seguinte. Se uma linha não declara uma
// expressão, o Go repete a expressão da linha anterior — incluindo iota,
// que então assume o novo valor da linha atual.
package main

import "fmt"

// Sem iota: cada valor escrito à mão.
const (
	SemIotaA = 0
	SemIotaB = 1
	SemIotaC = 2
)

// Com iota: a expressão "iota" se repete nas linhas seguintes,
// e o valor de iota incrementa automaticamente por linha.
const (
	ComIotaA = iota // 0
	ComIotaB        // 1 — Go repete "iota", e iota agora vale 1
	ComIotaC        // 2 — idem, iota vale 2
)

// Exemplo prático: status de um pedido como enum.
type Status int

const (
	Pendente Status = iota
	Pago
	Enviado
	Entregue
)

func main() {
	fmt.Println("Sem iota:", SemIotaA, SemIotaB, SemIotaC)
	fmt.Println("Com iota:", ComIotaA, ComIotaB, ComIotaC)

	fmt.Println()
	fmt.Println("Enum Status:")
	fmt.Println("  Pendente =", Pendente)
	fmt.Println("  Pago     =", Pago)
	fmt.Println("  Enviado  =", Enviado)
	fmt.Println("  Entregue =", Entregue)
}
