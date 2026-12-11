package main

import "fmt"

type Tarefa struct {
	ID        int
	Titulo    string
	Concluida bool
}

func main() {
	tarefas := []Tarefa{}
	tarefas = append(tarefas,
		Tarefa{ID: 1, Titulo: "Estudar Go", Concluida: false},
		Tarefa{ID: 2, Titulo: "Instalar o Go", Concluida: true},
		Tarefa{ID: 3, Titulo: "Fazer o PDI", Concluida: false},
	)

	for _, t := range tarefas {
		if t.Concluida {
			fmt.Printf("[x] %d - %s\n", t.ID, t.Titulo)
		} else {
			fmt.Printf("[ ] %d - %s\n", t.ID, t.Titulo)
		}
	}

	fmt.Printf("Você tem %d tarefas.\n", len(tarefas))

}
