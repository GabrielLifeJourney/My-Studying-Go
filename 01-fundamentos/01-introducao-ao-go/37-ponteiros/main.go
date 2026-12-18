package main

import "fmt"

func alterarValor(numero *int){
    *numero = 100
}

func main() {
    valor := 50

    endereco := &valor

    fmt.Println("Valor inicial:", valor)
    fmt.Println("Endereço da variável:", endereco)
    fmt.Println("Valor através do ponteiro:", *endereco)
    *endereco = 75

    fmt.Println("\nApós modificar pelo ponteiro:")
    fmt.Println("Valor:", valor)

    alterarValor(&valor)

    fmt.Println("\nApós chamar a função:")
    fmt.Println("Valor:", valor)
}

