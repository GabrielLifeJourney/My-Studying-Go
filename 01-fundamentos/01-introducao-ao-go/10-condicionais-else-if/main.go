package main

import "fmt"

func main() {
    var idade int = 15

    if idade < 13 {
        fmt.Println("Criança")
    } else if idade < 18 {
        fmt.Println("Adolecente")
    } else {
        fmt.Println("Adulto")
    }

}