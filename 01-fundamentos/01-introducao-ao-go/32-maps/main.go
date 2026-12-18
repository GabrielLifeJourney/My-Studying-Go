package main

import "fmt"

func main(){
    pessoa := map[string]string{
        "nome": "Gabriel",
        "linguagem": "Go",
        "nivel": "Iniciante",
    }

    fmt.Println(pessoa)
    fmt.Println("Nome:", pessoa["nome"])
    fmt.Println("Linguagem:", pessoa["linguagem"])
    fmt.Println("Nivel:", pessoa["nivel"])

    pessoa["idade"] = "23"
    pessoa["nivel"] = "Intermediário"

    fmt.Println("Map atualizado:", pessoa)

    delete(pessoa, "idade")

    fmt.Println("Map após remoção:", pessoa)
    valor,existe := pessoa["linguagem"]

    fmt.Println("Idade", valor)
    fmt.Println("A chave idade existe?", existe)

    pessoa["editor"] = "IntelliJ IDEA"
    fmt.Println("Editor:", pessoa)

    valorEditor, existeEditor := pessoa["editor"]

    fmt.Println("Valor do editor:", valorEditor)
    fmt.Println("O editor existe?", existeEditor)
}
