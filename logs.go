package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"time"
)

const formatoData = "2006-01-02 15:04:05"

// formataLinha monta uma linha do log no formato:
// 2026-06-01 15:11:39 | https://site | online=true | status=200 | tempo=312ms
func formataLinha(r Resultado, quando time.Time) string {
	status := "-"
	if r.StatusCode != 0 {
		status = strconv.Itoa(r.StatusCode)
	}

	linha := fmt.Sprintf("%s | %s | online=%t | status=%s | tempo=%dms",
		quando.Format(formatoData), r.Site, r.Online, status, r.Duracao.Milliseconds())

	if r.Erro != nil {
		linha += " | erro=" + r.Erro.Error()
	}
	return linha
}

// registraLogs acrescenta uma linha por resultado ao final do arquivo de log,
// criando o arquivo se ele ainda não existir.
func registraLogs(caminho string, resultados []Resultado, quando time.Time) error {
	arquivo, err := os.OpenFile(caminho, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("não foi possível abrir o log %s: %w", caminho, err)
	}

	for _, r := range resultados {
		if _, err := fmt.Fprintln(arquivo, formataLinha(r, quando)); err != nil {
			arquivo.Close()
			return fmt.Errorf("erro ao escrever no log: %w", err)
		}
	}

	return arquivo.Close()
}

func imprimeLogs(caminho string) error {
	conteudo, err := os.ReadFile(caminho)
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Println("Nenhum log registrado ainda. Inicie um monitoramento primeiro.")
		return nil
	}
	if err != nil {
		return fmt.Errorf("não foi possível ler o log %s: %w", caminho, err)
	}

	fmt.Print(string(conteudo))
	return nil
}
