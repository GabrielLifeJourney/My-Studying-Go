package main

import "fmt"

type Pessoa struct {
    Nome string
    Idade int
    Linguagem string
}

func main(){
    pessoa := Pessoa {
        Nome: "Gabriel",
        Idade: 23,
        Linguagem: "Go",
    }

    fmt.Println(pessoa)
    fmt.Println("Nome:",pessoa.Nome)
    fmt.Println("Idade",pessoa.Idade)
    fmt.Println("Linguagem",pessoa.Linguagem)

    pessoa.Nome = "Kelvyn"
    pessoa.Idade = 24

    fmt.Println("Pessoa atualizada:", pessoa)

    outraPessoa := Pessoa{
        Nome: "Ana",
        Idade: 22,
        Linguagem: "Java",
    }

    fmt.Println("Outra pessoa:", outraPessoa)

    meuPerfil := Pessoa {
        Nome: "Gabriel",
        Idade: 23,
        Linguagem: "Go",
    }

    meuPerfil.Nome = "Gabriel"
    meuPerfil.Idade = 23

    fmt.Println("Meu perfil:", meuPerfil)
}