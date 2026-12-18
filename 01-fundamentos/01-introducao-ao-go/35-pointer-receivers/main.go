package main

import "fmt"

type Pessoa struct {
    Nome  string
    Idade int
}


func (p Pessoa) Apresentar() {
    fmt.Println("Nome:", p.Nome)
    fmt.Println("Idade:", p.Idade)
}

func (p *Pessoa) FazerAniversario() {
    p.Idade++
}

func main() {
    pessoa := Pessoa{
        Nome:  "Gabriel",
        Idade: 23,
    }

    fmt.Println("Antes do aniversário:")
    pessoa.Apresentar()

    pessoa.FazerAniversario()

    fmt.Println("\nDepois do aniversário:")
    pessoa.Apresentar()
}