package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	versao       = "2.0.0"
	arquivoSites = "sites.txt"
	arquivoLog   = "log.txt"
	ciclos       = 3
	intervalo    = 3 * time.Minute
	timeout      = 10 * time.Second
)

func main() {
	entrada := bufio.NewScanner(os.Stdin)
	exibeIntroducao()

	for {
		exibeMenu()

		comando, ok := leComando(entrada)
		if !ok {
			return // fim da entrada (ex.: Ctrl+Z / Ctrl+D)
		}

		switch comando {
		case "1":
			if err := iniciarMonitoramento(arquivoSites, arquivoLog, ciclos, intervalo, timeout); err != nil {
				fmt.Println("Erro:", err)
			}
		case "2":
			if err := imprimeLogs(arquivoLog); err != nil {
				fmt.Println("Erro:", err)
			}
		case "0":
			fmt.Println("Saindo do programa")
			return
		default:
			fmt.Println("Não reconheço esse comando!")
		}
	}
}

func exibeIntroducao() {
	fmt.Println("Website Monitor - versão", versao)
}

func exibeMenu() {
	fmt.Println()
	fmt.Println("1 - Iniciar monitoramento")
	fmt.Println("2 - Exibir logs")
	fmt.Println("0 - Sair")
	fmt.Print("> ")
}

func leComando(entrada *bufio.Scanner) (string, bool) {
	if !entrada.Scan() {
		return "", false
	}
	return strings.TrimSpace(entrada.Text()), true
}
