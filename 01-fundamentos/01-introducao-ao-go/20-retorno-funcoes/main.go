package main

import "fmt"

func somar(a int, b int) int{
    return a + b
}
func multiplicar(a int, b int) int {
    return a * b
}

func main(){
    resultadoSoma := somar(25,15)
    resultadoMultiplicacao := multiplicar(5,4)

    fmt.Println("Soma: ", resultadoSoma)
    fmt.Println("Multiplicação: ", resultadoMultiplicacao)
}