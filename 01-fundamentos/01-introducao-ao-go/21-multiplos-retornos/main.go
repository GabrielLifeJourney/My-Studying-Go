package main

import "fmt"

func operacoes(a int,b int) (int,int,int){
    soma := a + b
    subtracao := a - b
    multiplicacao := a * b

    return soma, subtracao, multiplicacao
}

func main(){
    resultadoSoma, resultadoSubtracao, resultadoMultiplicacao := operacoes(20,5)

    fmt.Println("Soma:", resultadoSoma)
    fmt.Println("Subtração:", resultadoSubtracao)
    fmt.Println("Multiplicacao:", resultadoMultiplicacao)
}
