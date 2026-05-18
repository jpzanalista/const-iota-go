// Parte 4: pular valores no iota e reset por bloco
//
// Dois truques importantes:
//   1) O identificador em branco "_" descarta um valor de iota numa linha,
//      útil para começar a contagem em 1 ou pular um número reservado.
//   2) iota é LOCAL ao bloco const(...): cada bloco recomeça do zero.
package main

import "fmt"

// Truque 1: usar "_" para descartar uma linha (iota continua avançando).
const (
	A = iota // 0
	_        // 1 — descartado
	B        // 2
)

// Truque 2: reset por bloco. Cada const(...) recomeça do zero.
const (
	X = iota // 0
)
const (
	Y = iota // 0 — novo bloco, iota zerou
)

// Aplicação prática: tamanhos em bytes (KB, MB, GB) usando "_" + bit shift.
// A expressão "1 << (10 * iota)" se repete nas linhas seguintes, e iota
// muda por linha — gerando 2^10, 2^20, 2^30 etc.
const (
	_  = iota             // descarta 0
	KB = 1 << (10 * iota) // 1 << 10 = 1024
	MB                    // 1 << 20 = 1048576
	GB                    // 1 << 30 = 1073741824
)

func main() {
	fmt.Println("Pulando valor com _:")
	fmt.Println("  A =", A)
	fmt.Println("  B =", B)

	fmt.Println()
	fmt.Println("Reset por bloco:")
	fmt.Println("  X (bloco 1) =", X)
	fmt.Println("  Y (bloco 2) =", Y)

	fmt.Println()
	fmt.Println("Tamanhos em bytes:")
	fmt.Println("  KB =", KB)
	fmt.Println("  MB =", MB)
	fmt.Println("  GB =", GB)
}
