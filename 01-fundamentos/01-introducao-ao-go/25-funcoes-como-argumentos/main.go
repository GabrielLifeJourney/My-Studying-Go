package main

import "fmt"

func executarOperacao(a int,b int, operacao func(int,int) int) int {
    return operacao(a,b)
}
func somar(a int, b int) int {
    return a + b
}
func multiplicar(a int, b int) int {
    return a * b
}

func main() {
    resultadoSoma := executarOperacao(10,5, somar)
    resultadoMultiplicacao := executarOperacao(10,5,multiplicar)

    fmt.Println("Soma:", resultadoSoma)
    fmt.Println("Multiplicação:", resultadoMultiplicacao)
}