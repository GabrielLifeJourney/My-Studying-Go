package main

import "fmt"

func main(){
    var nome string
    var idade int

    fmt.Print("Digite seu nome: ")
    fmt.Scan(&nome)
    fmt.Print("Digite sua idade: ")
    fmt.Scan(&idade)

    fmt.Println("Olá,", nome)
    fmt.Println("Sua idade é:", idade)

}