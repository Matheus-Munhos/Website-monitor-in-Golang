package main

import (
	"fmt"
	"net/http"
	"sync"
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

// verificaSites verifica todos os sites ao mesmo tempo (uma goroutine por site)
// e devolve os resultados na mesma ordem da lista recebida.
func verificaSites(cliente *http.Client, sites []string) []Resultado {
	resultados := make([]Resultado, len(sites))
	var wg sync.WaitGroup

	for i, site := range sites {
		wg.Add(1)
		go func(i int, site string) {
			defer wg.Done()
			resultados[i] = verificaSite(cliente, site)
		}(i, site)
	}

	wg.Wait()
	return resultados
}

func iniciarMonitoramento(cfg Config) error {
	sites, err := leSitesDoArquivo(cfg.ArquivoSites)
	if err != nil {
		return err
	}
	if len(sites) == 0 {
		return fmt.Errorf("nenhum site encontrado em %s", cfg.ArquivoSites)
	}

	cliente := &http.Client{Timeout: cfg.Timeout}
	fmt.Printf("Monitorando %d site(s): %d ciclo(s), intervalo de %s\n", len(sites), cfg.Ciclos, cfg.Intervalo)

	for ciclo := 1; ciclo <= cfg.Ciclos; ciclo++ {
		fmt.Printf("\nCiclo %d de %d\n", ciclo, cfg.Ciclos)

		resultados := verificaSites(cliente, sites)
		for _, r := range resultados {
			exibeResultado(r)
		}

		if err := registraLogs(cfg.ArquivoLog, resultados, time.Now()); err != nil {
			return err
		}

		if ciclo < cfg.Ciclos {
			fmt.Printf("Aguardando %s até o próximo ciclo...\n", cfg.Intervalo)
			time.Sleep(cfg.Intervalo)
		}
	}

	fmt.Println("\nMonitoramento concluído. Resultados salvos em", cfg.ArquivoLog)
	return nil
}
