package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

const versao = "2.0.0"

// Config reúne as opções que podem ser alteradas por flags na linha de comando.
type Config struct {
	ArquivoSites string
	ArquivoLog   string
	Ciclos       int
	Intervalo    time.Duration
	Timeout      time.Duration
}

func main() {
	var cfg Config
	flag.StringVar(&cfg.ArquivoSites, "sites", "sites.txt", "arquivo com a lista de sites (um por linha)")
	flag.StringVar(&cfg.ArquivoLog, "log", "log.txt", "arquivo onde os resultados são registrados")
	flag.IntVar(&cfg.Ciclos, "ciclos", 3, "quantidade de rodadas de verificação")
	flag.DurationVar(&cfg.Intervalo, "intervalo", 3*time.Minute, "tempo de espera entre as rodadas (ex.: 30s, 5m, 1h)")
	flag.DurationVar(&cfg.Timeout, "timeout", 10*time.Second, "tempo máximo de espera pela resposta de cada site")
	direto := flag.Bool("monitorar", false, "inicia o monitoramento direto, sem exibir o menu")
	flag.Parse()

	if err := validaConfig(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(2)
	}

	if *direto {
		if err := iniciarMonitoramento(cfg); err != nil {
			fmt.Fprintln(os.Stderr, "Erro:", err)
			os.Exit(1)
		}
		return
	}

	executaMenu(cfg)
}

func validaConfig(cfg Config) error {
	if cfg.Ciclos < 1 {
		return fmt.Errorf("-ciclos deve ser maior ou igual a 1")
	}
	if cfg.Intervalo < 0 {
		return fmt.Errorf("-intervalo não pode ser negativo")
	}
	if cfg.Timeout <= 0 {
		return fmt.Errorf("-timeout deve ser maior que zero")
	}
	return nil
}

func executaMenu(cfg Config) {
	entrada := bufio.NewScanner(os.Stdin)
	fmt.Println("Website Monitor - versão", versao)

	for {
		exibeMenu()

		comando, ok := leComando(entrada)
		if !ok {
			return // fim da entrada (ex.: Ctrl+Z / Ctrl+D)
		}

		switch comando {
		case "1":
			if err := iniciarMonitoramento(cfg); err != nil {
				fmt.Println("Erro:", err)
			}
		case "2":
			if err := imprimeLogs(cfg.ArquivoLog); err != nil {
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
