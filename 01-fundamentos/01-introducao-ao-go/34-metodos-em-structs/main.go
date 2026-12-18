package main

import "fmt"

type Pessoa struct {
    Nome string
    Idade int
}

func (p Pessoa) apresentar() {
    fmt.Println("Olá, meu nome é", p.Nome)
    fmt.Println("Minha idade é", p.Idade)
}

func main() {
    pessoa := Pessoa{
        Nome: "Gabriel",
        Idade: 23,
    }

    pessoa.apresentar()
}