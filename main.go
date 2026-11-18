package main

import (
	"bufio"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const monitoramento = 3
const delay = 3 * time.Minute

func main() {

	for {

		exibeIntroducao()
		exibeMenu()
		comando := leComando()

		switch comando {
		case 1:
			iniciarMonitoramento()
		case 2:
			fmt.Println("Exibindo log...")
			imprimelogs()
		case 0:
			fmt.Println("Saindo do programa")
			os.Exit(0)

		default:
			fmt.Println("Não reconheço esse comando!")

		}

	}

}

func exibeIntroducao() {
	fmt.Println("")
	nome := "Matheus"
	versao := 1.1

	fmt.Println("Olá, Sr.", nome)
	fmt.Println("")
	fmt.Println("Este programa está na versao", versao)
	fmt.Println("")
}

func exibeMenu() {

	fmt.Println("1- Iniciar monitoramento")
	fmt.Println("2- Exibir Logs")
	fmt.Println("0- Sair")
	fmt.Println("")
}

func leComando() int {
	var comandoLido int
	fmt.Scan(&comandoLido)
	fmt.Println("O comando escolhido foi:", comandoLido)
	fmt.Println("")

	return comandoLido
}

func iniciarMonitoramento() {

	sites := leSitesDoArquivo()
	if len(sites) == 0 {
		fmt.Println("Nenhum site para monitorar.")
		return
	}

	for ciclo := 1; ciclo <= monitoramento; ciclo++ {
		for i, site := range sites {
			fmt.Println("Estou passando na posição", i, "do meu slice e essa posição tem o site:", site)
			testaSite(site)
			fmt.Println("")
		}

		if ciclo < monitoramento {
			time.Sleep(delay)
		}
	}

}

func testaSite(site string) {
	resp, err := http.Get(site)

	if err != nil {
		fmt.Println("Ocorreu um erro", err)
		registralog(site, false)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		fmt.Println("O site está ONLINE!")
		registralog(site, true)
	} else {
		fmt.Println("O site está OFFLINE")
		registralog(site, false)
	}

}

func leSitesDoArquivo() []string {

	var sites []string

	arquivo, err := os.Open("sites.txt")

	if err != nil {
		fmt.Println("Ocorreu um erro...", err)
		return nil
	}
	defer arquivo.Close()

	leitor := bufio.NewReader(arquivo)

	for {

		linha, err := leitor.ReadString('\n')
		linha = strings.TrimSpace(linha)

		if linha != "" {
			sites = append(sites, linha)
		}

		if err == io.EOF {
			break
		}

	}

	return sites

}

func registralog(site string, status bool) {

	arquivo, err := os.OpenFile("log.txt", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Println("Erro de:", err)
		return
	}
	defer arquivo.Close()

	arquivo.WriteString(time.Now().Format("02/01/2006 15:04:05") + " - " + site + " - online: " + strconv.FormatBool(status) + "\n")

	fmt.Println("Registrando", site, "status", status)

}

func imprimelogs() {

	arquivo, err := ioutil.ReadFile("log.txt")

	if err != nil {
		fmt.Println("Erro de:", err)
		return
	}

	fmt.Println(string(arquivo))

}
