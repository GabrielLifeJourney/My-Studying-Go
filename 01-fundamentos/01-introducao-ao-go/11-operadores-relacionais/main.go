package main

import "fmt"

func main(){
    var numero1 int = 20
    var numero2 int = 20

    fmt.Println("Igual: ", numero1 == numero2)
    fmt.Println("Diferente: ", numero1 != numero2)
    fmt.Println("Maior: ", numero1 > numero2)
    fmt.Println("Menor: ", numero1 < numero2)
    fmt.Println("Maior ou Igual", numero1 >= numero2)
    fmt.Println("Menor ou Igual", numero1 <= numero2)

    /*
        Operador	Significado
        ==	Igual
        !=	Diferente
        >	Maior
        <	Menor
        >=	Maior ou igual
        <=	Menor ou igual
    */
}