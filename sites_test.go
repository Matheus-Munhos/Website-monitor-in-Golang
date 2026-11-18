package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestLeSites(t *testing.T) {
	entrada := `
# comentário deve ser ignorado
https://exemplo.com/

  http://outro.com.br/pagina
`
	sites, err := leSites(strings.NewReader(entrada))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	esperado := []string{"https://exemplo.com/", "http://outro.com.br/pagina"}
	if !reflect.DeepEqual(sites, esperado) {
		t.Errorf("sites = %v, esperado %v", sites, esperado)
	}
}

func TestLeSitesURLInvalida(t *testing.T) {
	casos := []string{"exemplo.com", "ftp://exemplo.com", "https://"}

	for _, caso := range casos {
		_, err := leSites(strings.NewReader("https://ok.com\n" + caso))
		if err == nil {
			t.Errorf("esperava erro para %q", caso)
			continue
		}
		if !strings.Contains(err.Error(), "linha 2") {
			t.Errorf("erro deveria indicar a linha 2, veio: %v", err)
		}
	}
}

func TestLeSitesDoArquivoInexistente(t *testing.T) {
	if _, err := leSitesDoArquivo("nao-existe.txt"); err == nil {
		t.Error("esperava erro ao abrir arquivo inexistente")
	}
}
