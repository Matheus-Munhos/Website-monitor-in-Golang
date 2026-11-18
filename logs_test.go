package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var momentoFixo = time.Date(2026, 6, 1, 15, 11, 39, 0, time.Local)

func TestFormataLinha(t *testing.T) {
	online := Resultado{Site: "https://ok.com", Online: true, StatusCode: 200, Duracao: 312 * time.Millisecond}
	esperado := "2026-06-01 15:11:39 | https://ok.com | online=true | status=200 | tempo=312ms"
	if got := formataLinha(online, momentoFixo); got != esperado {
		t.Errorf("\nveio:     %s\nesperado: %s", got, esperado)
	}

	comErro := Resultado{Site: "https://fora.com", Erro: errors.New("connection refused")}
	esperado = "2026-06-01 15:11:39 | https://fora.com | online=false | status=- | tempo=0ms | erro=connection refused"
	if got := formataLinha(comErro, momentoFixo); got != esperado {
		t.Errorf("\nveio:     %s\nesperado: %s", got, esperado)
	}
}

func TestRegistraLogsAcrescentaAoFinal(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "log.txt")
	resultados := []Resultado{{Site: "https://a.com", Online: true, StatusCode: 200}}

	for i := 0; i < 2; i++ {
		if err := registraLogs(caminho, resultados, momentoFixo); err != nil {
			t.Fatalf("erro ao registrar: %v", err)
		}
	}

	conteudo, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	linhas := strings.Split(strings.TrimSpace(string(conteudo)), "\n")
	if len(linhas) != 2 {
		t.Errorf("esperava 2 linhas no log, veio %d:\n%s", len(linhas), conteudo)
	}
}

func TestImprimeLogsSemArquivo(t *testing.T) {
	if err := imprimeLogs(filepath.Join(t.TempDir(), "nao-existe.txt")); err != nil {
		t.Errorf("log inexistente não deveria gerar erro, veio: %v", err)
	}
}
