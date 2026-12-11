package main

import "testing"

func TestLimparCEP(t *testing.T) {
	casos := []struct {
		nome     string
		entrada  string
		esperado string
		querErro bool
	}{
		{"só números", "01001000", "01001000", false},
		{"com traço", "01001-000", "01001000", false},
		{"com espaços", "  01001-000 ", "01001000", false},
		{"curto demais", "123", "", true},
		{"com letras", "0100100a", "", true},
		{"vazio", "", "", true},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			resultado, err := limparCEP(c.entrada)

			if c.querErro && err == nil {
				t.Fatalf("esperava erro para %q, mas não veio", c.entrada)
			}
			if !c.querErro && err != nil {
				t.Fatalf("não esperava erro para %q, veio: %v", c.entrada, err)
			}
			if resultado != c.esperado {
				t.Errorf("limparCEP(%q) = %q, esperado %q", c.entrada, resultado, c.esperado)
			}
		})
	}
}
