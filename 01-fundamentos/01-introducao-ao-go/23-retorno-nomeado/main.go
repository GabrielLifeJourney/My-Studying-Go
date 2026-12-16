package main

import "fmt"

func calcular(a int, b int) (soma int, subtracao int, multiplicacao int) {
    soma = a + b
    subtracao = a - b
    multiplicacao = a * b

    return
}

func main(){
    resultadoSoma, resultadoSubtracao , resultadoMultiplicacao := calcular(20,5)

    fmt.Println("Soma:", resultadoSoma)
    fmt.Println("Subtração:", resultadoSubtracao)
    fmt.Println("Multiplicação:", resultadoMultiplicacao)
}