// Parte 2: constantes tipadas vs sem tipo (untyped)
//
// Em Go, uma constante pode ter um tipo fixo ou ser "sem tipo" (untyped).
// A versão sem tipo é mais flexível: o compilador adapta o tipo ao contexto
// onde a constante é usada, evitando conversões manuais.
package main

import "fmt"

// Constante TIPADA: trava o valor no tipo int.
const tipada int = 10

// Constante SEM TIPO: o tipo será inferido conforme o uso.
const semTipo = 10

func main() {
	// A constante "semTipo" se adapta a vários tipos sem conversão explícita.
	var a int32 = semTipo
	var b float64 = semTipo
	var c uint8 = semTipo

	fmt.Printf("tipada               = %v (tipo: %T)\n", tipada, tipada)
	fmt.Printf("semTipo como int32   = %v (tipo: %T)\n", a, a)
	fmt.Printf("semTipo como float64 = %v (tipo: %T)\n", b, b)
	fmt.Printf("semTipo como uint8   = %v (tipo: %T)\n", c, c)

	// O que NÃO compila com a constante tipada:
	//
	//   var d int32 = tipada
	//   // erro: cannot use tipada (type int) as type int32 in assignment
	//
	// Para usar uma constante tipada em outro tipo, é preciso converter:
	//
	//   var d int32 = int32(tipada)  // explicito
}
