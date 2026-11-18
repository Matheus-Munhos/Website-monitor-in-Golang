package main

import (
	"fmt"
	"net/http"
	"time"
)

// Resultado guarda o que aconteceu na verificação de um site.
type Resultado struct {
	Site       string
	Online     bool
	StatusCode int // 0 quando a requisição nem chegou a receber resposta
	Duracao    time.Duration
	Erro       error
}

// verificaSite faz uma requisição GET e considera o site online quando a
// resposta tem status 2xx ou 3xx. Redirecionamentos são seguidos pelo cliente.
func verificaSite(cliente *http.Client, site string) Resultado {
	resultado := Resultado{Site: site}
	inicio := time.Now()

	resp, err := cliente.Get(site)
	resultado.Duracao = time.Since(inicio)
	if err != nil {
		resultado.Erro = err
		return resultado
	}
	defer resp.Body.Close()

	resultado.StatusCode = resp.StatusCode
	resultado.Online = resp.StatusCode >= 200 && resp.StatusCode < 400
	return resultado
}

func exibeResultado(r Resultado) {
	switch {
	case r.Erro != nil:
		fmt.Printf("  [OFFLINE] %s - erro: %v\n", r.Site, r.Erro)
	case r.Online:
		fmt.Printf("  [ONLINE]  %s - status %d em %dms\n", r.Site, r.StatusCode, r.Duracao.Milliseconds())
	default:
		fmt.Printf("  [OFFLINE] %s - status %d em %dms\n", r.Site, r.StatusCode, r.Duracao.Milliseconds())
	}
}

func iniciarMonitoramento(arquivoSites, arquivoLog string, ciclos int, intervalo, timeout time.Duration) error {
	sites, err := leSitesDoArquivo(arquivoSites)
	if err != nil {
		return err
	}
	if len(sites) == 0 {
		return fmt.Errorf("nenhum site encontrado em %s", arquivoSites)
	}

	cliente := &http.Client{Timeout: timeout}
	fmt.Printf("Monitorando %d site(s): %d ciclo(s), intervalo de %s\n", len(sites), ciclos, intervalo)

	for ciclo := 1; ciclo <= ciclos; ciclo++ {
		fmt.Printf("\nCiclo %d de %d\n", ciclo, ciclos)

		resultados := make([]Resultado, 0, len(sites))
		for _, site := range sites {
			r := verificaSite(cliente, site)
			exibeResultado(r)
			resultados = append(resultados, r)
		}

		if err := registraLogs(arquivoLog, resultados, time.Now()); err != nil {
			return err
		}

		if ciclo < ciclos {
			fmt.Printf("Aguardando %s até o próximo ciclo...\n", intervalo)
			time.Sleep(intervalo)
		}
	}

	fmt.Println("\nMonitoramento concluído. Resultados salvos em", arquivoLog)
	return nil
}
