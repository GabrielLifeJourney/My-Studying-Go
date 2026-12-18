package main

import "fmt"

func somar(a, b int) int {
	return a + b
}

func dividir(a, b float64) (float64, string) {
	if b == 0 {
		return 0, "Não é possível dividir por zero"
	}

	return a / b, "Divisão realizada com sucesso"
}

func calcular(a, b int) (resultado int) {
	resultado = a * b
	return
}

type Pessoa struct {
	Nome  string
	Idade int
}

func apresentarPessoa(p Pessoa) {
	fmt.Println("Nome:", p.Nome)
	fmt.Println("Idade:", p.Idade)
}

func fazerAniversario(p *Pessoa) {
	p.Idade++
}

func main() {
	fmt.Println("=== Soma ===")
	fmt.Println("Resultado:", somar(10, 5))

	fmt.Println("\n=== Divisão ===")
	resultado, mensagem := dividir(20, 4)
	fmt.Println("Resultado:", resultado)
	fmt.Println("Mensagem:", mensagem)

	fmt.Println("\n=== Divisão por zero ===")
	resultado, mensagem = dividir(20, 0)
	fmt.Println("Resultado:", resultado)
	fmt.Println("Mensagem:", mensagem)

	fmt.Println("\n=== Retorno nomeado ===")
	fmt.Println("Resultado:", calcular(5, 3))

	fmt.Println("\n=== Struct e ponteiro ===")
	pessoa := Pessoa{
		Nome:  "Gabriel",
		Idade: 23,
	}

	apresentarPessoa(pessoa)

	fazerAniversario(&pessoa)

	fmt.Println("\n=== Após aniversário ===")
	apresentarPessoa(pessoa)
}