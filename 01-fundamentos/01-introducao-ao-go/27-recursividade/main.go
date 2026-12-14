package main

import "fmt"

func contagemRegressiva(numero int) {
    if numero == 0 {
        fmt.Println("Fim!")
        return
    }
    fmt.Println(numero)

    contagemRegressiva(numero - 1)
}
func contagemProgressiva(numero int) {
    if numero > 10 {
        fmt.Println("Fim!")
        return
    }
    fmt.Println(numero)

    contagemProgressiva(numero + 1)
}


func main(){
    contagemRegressiva(10)
    contagemProgressiva(1)

}
