package main

import (
	"bufio"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
)

// leSitesDoArquivo abre o arquivo informado e devolve a lista de sites válidos.
func leSitesDoArquivo(caminho string) ([]string, error) {
	arquivo, err := os.Open(caminho)
	if err != nil {
		return nil, fmt.Errorf("não foi possível abrir %s: %w", caminho, err)
	}
	defer arquivo.Close()

	return leSites(arquivo)
}

// leSites lê um site por linha. Linhas em branco e linhas iniciadas com "#"
// (comentários) são ignoradas. Cada site precisa ser uma URL http ou https.
func leSites(r io.Reader) ([]string, error) {
	var sites []string
	scanner := bufio.NewScanner(r)
	numeroLinha := 0

	for scanner.Scan() {
		numeroLinha++
		linha := strings.TrimSpace(scanner.Text())

		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}

		if err := validaURL(linha); err != nil {
			return nil, fmt.Errorf("linha %d: %w", numeroLinha, err)
		}

		sites = append(sites, linha)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro ao ler a lista de sites: %w", err)
	}

	return sites, nil
}

func validaURL(site string) error {
	u, err := url.Parse(site)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("URL inválida %q (use o formato http://... ou https://...)", site)
	}
	return nil
}
