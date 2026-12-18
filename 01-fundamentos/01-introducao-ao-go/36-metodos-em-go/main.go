package main

import "fmt"

type Conta struct {
    Titular string
    Saldo float64
    Ativa bool
}

func (c Conta) ConsultarSaldo() {
    fmt.Printf("Titular: %s\n", c.Titular)
    fmt.Printf("Saldo: R$ %.2f\n", c.Saldo)
    fmt.Printf("Conta ativa: %t\n", c.Ativa)
}

func (c *Conta) Depositar(valor float64) {
    if valor > 0 {
        c.Saldo += valor
    }
}

func (c *Conta) Sacar(valor float64) {
    if valor > 0 && valor <= c.Saldo {
        c.Saldo -= valor
    }
}

func main() {
    conta := Conta {
        Titular: "Gabriel",
        Saldo: 500,
        Ativa: true,
    }
    fmt.Println("=== Saldo inicial ===")
    conta.ConsultarSaldo()

    conta.Depositar(600)

    fmt.Println("\n=== Após depósito ===")
    conta.ConsultarSaldo()

    conta.Sacar(600)

    fmt.Println("\n=== Após saque ===")
    conta.ConsultarSaldo()
}

