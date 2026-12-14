# My-Studying-Go

### Da lógica ao código: construindo minha evolução como desenvolvedor Go.

Este repositório documenta minha jornada de aprendizado em Go (Golang), reunindo códigos, exercícios, experimentos e implementações desenvolvidas ao longo dos meus estudos.

Mais do que armazenar conteúdos, este projeto representa meu compromisso com a evolução técnica: compreender conceitos, investigar problemas, desenvolver soluções e aprender com cada experiência.

Meu objetivo é construir uma base sólida em programação, fortalecer meu raciocínio lógico e evoluir progressivamente para o desenvolvimento Backend.

> Aprender não é apenas reproduzir código. É compreender, questionar, praticar e evoluir.

---

## Sobre o projeto

O **My-Studying-Go** é meu espaço pessoal de estudos, prática e desenvolvimento utilizando a linguagem Go.

Aqui organizo conhecimentos adquiridos por meio de diferentes fontes de aprendizado, registrando exemplos, exercícios, implementações e descobertas realizadas durante minha formação.

Cada diretório representa uma etapa dessa jornada e mantém um histórico organizado dos assuntos estudados.

Este projeto está em constante evolução, assim como meu conhecimento.

---

## 🧠 Raciocínio técnico e tomada de decisão

### O que acontece por trás de cada linha de código?

Este repositório não existe apenas para armazenar códigos de aulas e exercícios. Quero também documentar como desenvolvo meu raciocínio, identifico dificuldades e tomo decisões durante a resolução de problemas.

Aprender programação vai muito além de reproduzir exemplos. É necessário compreender o funcionamento do código, questionar escolhas, investigar erros e entender por que determinada solução funciona.

**Não quero apenas saber como escrever um código. Quero entender por que ele funciona.**

### Como tomo minhas decisões de estudo

Durante meus estudos, procuro combinar diferentes formas de aprendizado:

- **Documentação oficial:** compreender os recursos e fundamentos da linguagem.
- **Cursos e aulas:** acompanhar explicações e exemplos práticos.
- **Exercícios:** desenvolver lógica e capacidade de resolução de problemas.
- **Projetos práticos:** transformar conhecimentos em implementações reais.

A intenção não é apenas consumir conteúdo, mas transformar conhecimento em capacidade de implementação.

### Perguntas que orientam meu aprendizado

| Pergunta | O que procuro compreender |
|---|---|
| Por que estou aprendendo este conceito? | Qual problema ele resolve? |
| Entendi ou apenas reproduzi o código? | Consigo explicar seu funcionamento? |
| Existe outra maneira de resolver? | Quais são as diferenças entre as soluções? |
| Por que meu código não funcionou? | Qual foi a causa do comportamento inesperado? |
| Como posso melhorar minha solução? | Existe uma implementação mais clara ou simples? |
| Como sei que a solução está correta? | Testei e verifiquei o resultado? |
| O que devo registrar em um commit? | Qual alteração foi realizada e por quê? |
| O que aprendi com esse erro? | Como posso aplicar esse aprendizado futuramente? |

### Aprendizado aplicado ao código

Durante os estudos com Go, procuro compreender não apenas a sintaxe, mas também os fundamentos da linguagem e suas aplicações no desenvolvimento de software.

Quero desenvolver conhecimentos sobre:

- Organização de pacotes e módulos.
- Variáveis, constantes e tipos de dados.
- Estruturas de controle.
- Funções e métodos.
- Arrays, slices e maps.
- Ponteiros e gerenciamento de memória.
- Structs e interfaces.
- Tratamento de erros.
- Concorrência com goroutines e channels.
- Testes e boas práticas de desenvolvimento.

Quando encontro um comportamento diferente do esperado, procuro investigar sua causa antes de alterar o código.

Dessa maneira, cada dificuldade pode se transformar em aprendizado.

### Versionamento e organização

O Git e o GitHub fazem parte do meu processo de aprendizado.

Utilizo o controle de versão para acompanhar minha evolução, organizar alterações e documentar o desenvolvimento do projeto.

Algumas convenções que utilizo como referência:

- `feat`: inclusão de funcionalidades ou novos conteúdos.
- `fix`: correção de problemas.
- `docs`: alterações na documentação.
- `refactor`: melhoria interna do código.
- `test`: inclusão ou alteração de testes.

Meu objetivo é construir um histórico compreensível, no qual cada commit represente uma alteração com propósito definido.

### Meu critério de evolução

Quero desenvolver a capacidade de:

1. Compreender o problema antes de tentar resolvê-lo.
2. Investigar o comportamento do código.
3. Considerar diferentes alternativas.
4. Justificar minhas escolhas.
5. Implementar e testar uma solução.
6. Revisar o resultado e identificar melhorias.
7. Registrar o que aprendi durante o processo.

**Não espero ter todas as respostas enquanto estou aprendendo. Quero desenvolver a capacidade de investigar com autonomia, reconhecer meus erros e justificar minhas decisões com evidências.**

Este repositório é o registro público dessa evolução.

---

## 🌳 Organização do repositório

O projeto está organizado em oito módulos de aprendizado, estruturados para acompanhar minha evolução progressiva com Go.

```text
My-Studying-Go/
│
├── 01-fundamentos/
│   └── 01-introducao-ao-go/
│       ├── 02-print-e-println/
│       │   └── main.go
│       ├── 03-variaveis/
│       │   └── main.go
│       ├── 04-constantes/
│       │   └── main.go
│       ├── 05-tipos-de-dados/
│       │   └── main.go
│       ├── 06-operacoes-matematicas/
│       │   └── main.go
│       ├── 07-entrada-de-dados/
│       │   └── main.go
│       ├── 08-scanln/
│       │   └── main.go
│       ├── 09-condicionais/
│       │   └── main.go
│       ├── 10-condicionais-else-if/
│       │   └── main.go
│       ├── 11-operadores-relacionais/
│       │   └── main.go
│       ├── 12-operadores-logicos-e-ou-nao/
│       │   └── main.go
│       ├── 13-switch/
│       │   └── main.go
│       ├── 14-for-basico/
│       │   └── main.go
│       └── main.go
│
├── .idea/
├── .gitignore
├── LICENSE
├── go.mod
└── README.md
```

*Esta árvore representa os arquivos e diretórios existentes na branch `feat/studying`. Os módulos 02 a 08 continuam no planejamento e serão adicionados conforme os estudos avançarem.*

### 01 — Fundamentos

Primeiro contato com a linguagem Go e seus principais conceitos.

**Conteúdos previstos:**

- Introdução ao Go.
- Instalação e configuração do ambiente.
- Hello World.
- Estrutura de um programa Go.
- Pacotes e funções principais.
- Print e Println.
- Variáveis, constantes e tipos primitivos.

### 02 — Controle de Fluxo

Estudo das estruturas responsáveis por controlar a execução dos programas.

**Conteúdos previstos:**

- `if` e `else`.
- `switch`.
- `for`.
- `break` e `continue`.
- Estruturas de repetição e decisão.

### 03 — Funções

Organização e reutilização de código por meio de funções.

**Conteúdos previstos:**

- Declaração de funções.
- Parâmetros e argumentos.
- Retorno de valores.
- Múltiplos retornos.
- Funções anônimas.
- Closures.
- Defer.

### 04 — Estruturas de Dados

Estudo das principais estruturas utilizadas para armazenar e manipular informações.

**Conteúdos previstos:**

- Arrays.
- Slices.
- Maps.
- Iteração sobre coleções.
- Manipulação de dados.

### 05 — Ponteiros e Memória

Compreensão de referências e gerenciamento de memória.

**Conteúdos previstos:**

- Conceito de ponteiros.
- Endereços de memória.
- Operadores `&` e `*`.
- Passagem de valores e referências.
- Noções de gerenciamento de memória.

### 06 — Structs e Interfaces

Estudo da organização de dados e abstração em Go.

**Conteúdos previstos:**

- Structs.
- Campos e métodos.
- Composição.
- Interfaces.
- Implementação implícita de interfaces.
- Encapsulamento e organização de tipos.

### 07 — Concorrência

Introdução aos mecanismos de concorrência da linguagem Go.

**Conteúdos previstos:**

- Goroutines.
- Channels.
- Buffered e unbuffered channels.
- Select.
- WaitGroup.
- Mutex.
- Sincronização de tarefas.

### 08 — Projetos Práticos

Aplicação dos conhecimentos adquiridos na construção de pequenos projetos.

**Conteúdos previstos:**

- Aplicações de linha de comando.
- Manipulação de arquivos.
- Consumo de APIs.
- Comunicação HTTP.
- Testes automatizados.
- Pequenos projetos voltados ao Backend.

---

## 📚 Fontes de aprendizado

Os estudos serão realizados com apoio de documentação oficial, cursos, plataformas educacionais e materiais complementares.

| Plataforma | Finalidade |
|---|---|
| [Go Documentation](https://go.dev/doc/) | Documentação oficial da linguagem |
| [A Tour of Go](https://go.dev/tour/) | Introdução interativa à linguagem |
| [Go by Example](https://gobyexample.com/) | Exemplos práticos de Go |
| [Exercism](https://exercism.org/tracks/go) | Exercícios e prática de programação |
| [Effective Go](https://go.dev/doc/effective_go) | Boas práticas e estilo de programação |

Os materiais de terceiros permanecem atribuídos aos seus respectivos autores e responsáveis. Os códigos e registros desenvolvidos por mim são organizados neste repositório para documentar meu aprendizado.

---

## 🛠️ Tecnologias e ferramentas

| Tecnologia ou ferramenta | Utilização |
|---|---|
| **Go (Golang)** | Linguagem principal dos estudos |
| **IntelliJ IDEA** | Ambiente de desenvolvimento |
| **Git** | Controle de versão |
| **GitHub** | Hospedagem e documentação do projeto |

---

## 📈 Progresso do projeto

Este repositório representa uma jornada de aprendizado em andamento.

Novos conteúdos, exercícios, anotações e projetos serão incorporados gradualmente.

A organização poderá ser aprimorada à medida que novos assuntos forem estudados.

Mais importante do que a quantidade de conteúdos registrados é a capacidade de compreender, aplicar e evoluir com o conhecimento adquirido.

---

## 🎯 Objetivos

Meus objetivos durante essa jornada são:

- Consolidar os fundamentos da linguagem Go.
- Desenvolver raciocínio lógico e capacidade de resolução de problemas.
- Compreender os principais recursos da linguagem.
- Aprender boas práticas de desenvolvimento.
- Desenvolver projetos próprios.
- Conhecer ferramentas utilizadas no desenvolvimento Backend.
- Evoluir na utilização de Git e GitHub.
- Construir um histórico público e organizado da minha evolução como desenvolvedor.
- Preparar uma base técnica consistente para atuar com desenvolvimento Backend.

---

## 📄 Direitos autorais

Copyright (c) 2026 Gabriel Silva.

Consulte o arquivo [LICENSE](./LICENSE) para conhecer os termos de utilização e distribuição deste projeto.

Os conteúdos de terceiros permanecem sob os direitos e licenças de seus respectivos proprietários.

---

**Projeto:** My-Studying-Go  
**Autor:** Gabriel Silva  
**Linguagem:** Go (Golang)  
**Área de interesse:** Desenvolvimento Backend  
**Status:** Em desenvolvimento  
**Repositório:** [GitHub — My-Studying-Go](https://github.com/GabrielLifeJourney/My-Studying-Go)

## 👤 Autor

<div align="center">
  <a href="https://github.com/GabrielLifeJourney">
    <img src="https://github.com/GabrielLifeJourney.png" width="120" alt="Foto do autor">
  </a>
  <br>
  <strong>Gabriel Silva</strong>
  <br>
  <a href="https://github.com/GabrielLifeJourney">Meu GitHub</a>
</div>