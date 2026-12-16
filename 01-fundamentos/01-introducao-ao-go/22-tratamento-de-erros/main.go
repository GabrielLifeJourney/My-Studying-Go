package main

import (
    "errors"
    "fmt"
)

func dividir(a float64, b float64 ) (float64, error) {
    if b == 0 {
        return 0, errors.New("não é possível dividir por zero")
    }

    return a / b, nil
}

func main() {
    resultado, erro := dividir(10,0)

    if erro != nil {
        fmt.Println("Erro:", erro)
        return
    }
    fmt.Println("Resultado:", resultado)
}