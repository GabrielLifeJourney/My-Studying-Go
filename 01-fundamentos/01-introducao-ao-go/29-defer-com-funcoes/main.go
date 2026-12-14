package main

import "fmt"

func iniciar(){
    fmt.Println("Iniciando operação...")
}
func finalizar(){
    fmt.Println("Finalizando operação...")
}
func salvarDados(){
    fmt.Println("Salvando dados...")
}

func main() {
    defer finalizar()
    defer salvarDados()

    iniciar()
    fmt.Println("Executando operação...")
}