// Parte 5: bitmask — combinar flags com 1 << iota
//
// Quando várias opções podem ser combinadas (como permissões), cada uma
// deve ocupar um BIT diferente. Assim, juntá-las com "|" (OR bit a bit)
// nunca causa colisão. A expressão "1 << iota" desloca o bit 1 para a
// esquerda em cada linha, gerando exatamente os bits 0, 1, 2, 3, ...
package main

import "fmt"

type Permissao int

const (
	Ler      Permissao = 1 << iota // 1 << 0 = 001 = 1
	Escrever                       // 1 << 1 = 010 = 2
	Executar                       // 1 << 2 = 100 = 4
)

func main() {
	// Combinar flags com "|": cada bit fica ativo em sua posição.
	p := Ler | Escrever
	fmt.Printf("p = Ler | Escrever  = %d (binario: %03b)\n", p, p)

	// Verificar se uma flag está ligada com "&": o bit precisa estar em 1.
	temLer := p&Ler != 0
	temExec := p&Executar != 0
	fmt.Printf("p tem Ler?       %v\n", temLer)
	fmt.Printf("p tem Executar?  %v\n", temExec)

	// Mostrando cada flag individualmente:
	fmt.Println()
	fmt.Printf("Ler       = %d (binario: %03b)\n", Ler, Ler)
	fmt.Printf("Escrever  = %d (binario: %03b)\n", Escrever, Escrever)
	fmt.Printf("Executar  = %d (binario: %03b)\n", Executar, Executar)
}
