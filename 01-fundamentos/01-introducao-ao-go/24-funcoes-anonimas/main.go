package main

import "fmt"

func main(){
   saudacao := func() {
        fmt.Println("Olá, Gabriel!")
        fmt.Println("Estou aprendendo funções anônimas em Go.")
   }
    calcular := func(a int, b int) int {
        return a + b
    }

    saudacao()
    resultado := calcular(25,15)
    fmt.Println("Resultado da soma:", resultado)
}