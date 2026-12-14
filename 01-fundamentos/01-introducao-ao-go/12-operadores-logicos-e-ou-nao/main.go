package main

import "fmt"

func main(){
    var idade int = 16
    var temDocumento bool = false

    fmt.Println("E (&&):", idade >= 18 && temDocumento)
    fmt.Println("OU (||)", idade >= 18 || temDocumento)
    fmt.Println("NÃO (!)", !temDocumento)
}