package main

import "fmt"

func criarContador() func() int {
    contador := 0

    return func() int {
        contador++
        return contador
    }
}

func main(){
    meuContador := criarContador()
    outroContador := criarContador()

    fmt.Println("Contador 1:",meuContador())
    fmt.Println("Contador 1:",meuContador())
    fmt.Println("Contador 1:",meuContador())

    fmt.Println("Contador 2:",outroContador())
    fmt.Println("Contador 2:",outroContador())
}