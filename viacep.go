package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Endereco representa a resposta da API ViaCEP.
type Endereco struct {
	CEP        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Cidade     string `json:"localidade"`
	UF         string `json:"uf"`
}

// Erros seguros para exibir ao usuário.
var (
	ErrCEPInvalido      = errors.New("CEP inválido: use 8 números, ex: 01001-000")
	ErrCEPNaoEncontrado = errors.New("CEP não encontrado")
)

var cliente = &http.Client{Timeout: 5 * time.Second}

// limparCEP normaliza o CEP para 8 dígitos, sem traço nem espaços.
func limparCEP(cep string) (string, error) {
	cep = strings.TrimSpace(cep)
	cep = strings.ReplaceAll(cep, "-", "")

	if len(cep) != 8 {
		return "", ErrCEPInvalido
	}

	for _, c := range cep {
		if c < '0' || c > '9' {
			return "", ErrCEPInvalido
		}
	}

	return cep, nil
}

// buscarCEP consulta a API ViaCEP e devolve o endereço.
func buscarCEP(cep string) (Endereco, error) {
	cep, err := limparCEP(cep)
	if err != nil {
		return Endereco{}, err
	}

	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", cep)

	resp, err := cliente.Get(url)
	if err != nil {
		return Endereco{}, fmt.Errorf("erro ao chamar a API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Endereco{}, fmt.Errorf("API respondeu com status %d", resp.StatusCode)
	}

	var endereco Endereco
	if err := json.NewDecoder(resp.Body).Decode(&endereco); err != nil {
		return Endereco{}, fmt.Errorf("erro ao ler o JSON: %w", err)
	}

	// Quando o CEP não existe, a ViaCEP responde {"erro": "true"} sem cidade.
	if endereco.Cidade == "" {
		return Endereco{}, ErrCEPNaoEncontrado
	}

	return endereco, nil
}
