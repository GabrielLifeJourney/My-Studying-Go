package main

import "fmt"

func main(){
    fmt.Println("Inicio da função")

    defer fmt.Println("Esta mensagem aparece por último")
    defer fmt.Println("Mensagem A")
    defer fmt.Println("Mensagem B")

    fmt.Println("Fim do código principal")
}