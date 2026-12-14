package main

import "fmt"

func saudacao(nome string) {
    fmt.Println("Olá,", nome)
}
func apresentacao(nome string,linguagem string) {
    fmt.Println("Meu nome é", nome)
    fmt.Println("Estou aprendendo", linguagem)
}

func main(){
    saudacao("Gabriel")
    saudacao("Mauricio")

    apresentacao("Gabriel","Go")
}