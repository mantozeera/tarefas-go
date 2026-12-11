package main

import (
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
)

// DadosPagina alimenta templates/index.html.
type DadosPagina struct {
	CEP      string
	Endereco *Endereco
	Erro     string
}

var pagina = template.Must(template.ParseFiles("templates/index.html"))

// paginaInicial renderiza o formulário e, se vier ?cep=, o resultado da busca.
func paginaInicial(w http.ResponseWriter, r *http.Request) {
	dados := DadosPagina{}

	cep := r.URL.Query().Get("cep")
	if cep != "" {
		dados.CEP = cep

		endereco, err := buscarCEP(cep)
		switch {
		case err == nil:
			dados.Endereco = &endereco
		case errors.Is(err, ErrCEPInvalido), errors.Is(err, ErrCEPNaoEncontrado):
			dados.Erro = err.Error()
		default:
			log.Println("falha na consulta:", err)
			dados.Erro = "Não foi possível consultar o CEP agora. Tente novamente."
		}
	}

	if err := pagina.Execute(w, dados); err != nil {
		log.Println("erro ao montar a página:", err)
	}
}

func main() {
	http.HandleFunc("/", paginaInicial)

	porta := os.Getenv("PORTA")
	if porta == "" {
		porta = "8081"
	}

	log.Printf("Servidor rodando em http://localhost:%s", porta)
	log.Fatal(http.ListenAndServe(":"+porta, nil))
}
