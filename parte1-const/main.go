// Parte 1: const em Go
//
// Uma constante guarda um valor que precisa ser conhecido pelo compilador
// antes do programa rodar. Por isso, ela só pode ser inicializada com
// expressões resolvidas em tempo de compilação.
package main

import "fmt"

// Constantes simples: valores literais que o compilador já conhece.
const Pi = 3.14159
const nome = "go"

// Expressões com operadores e literais também são permitidas,
// porque o compilador consegue calcular o resultado.
const MaxTentativas = 5 * 2

// O que NÃO é permitido em const (e por quê):
//
//   const agora = time.Now()        // chamada de função em tempo de execução
//   const host  = os.Getenv("HOST") // leitura do ambiente em tempo de execução
//   const dobro = x * 2             // depende de uma variável (var pode mudar)
//
// Esses casos só funcionam com "var", porque o valor só nasce com o programa
// rodando — não no momento da compilação.

func main() {
	fmt.Println("Pi             =", Pi)
	fmt.Println("nome           =", nome)
	fmt.Println("MaxTentativas  =", MaxTentativas)
}
