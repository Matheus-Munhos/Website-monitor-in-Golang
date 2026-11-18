package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func servidorComStatus(t *testing.T, status int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestVerificaSiteStatus(t *testing.T) {
	casos := []struct {
		status int
		online bool
	}{
		{http.StatusOK, true},
		{http.StatusNoContent, true},
		{http.StatusNotModified, true},
		{http.StatusNotFound, false},
		{http.StatusInternalServerError, false},
	}

	cliente := &http.Client{Timeout: 2 * time.Second}
	for _, c := range casos {
		srv := servidorComStatus(t, c.status)
		r := verificaSite(cliente, srv.URL)

		if r.Online != c.online || r.StatusCode != c.status || r.Erro != nil {
			t.Errorf("status %d: online=%v status=%d erro=%v, esperado online=%v",
				c.status, r.Online, r.StatusCode, r.Erro, c.online)
		}
	}
}

func TestVerificaSiteForaDoAr(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // ninguém mais escuta nesse endereço

	r := verificaSite(&http.Client{Timeout: 2 * time.Second}, url)
	if r.Online || r.Erro == nil || r.StatusCode != 0 {
		t.Errorf("esperava offline com erro, veio online=%v status=%d erro=%v", r.Online, r.StatusCode, r.Erro)
	}
}

func TestVerificaSiteTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	t.Cleanup(srv.Close)

	r := verificaSite(&http.Client{Timeout: 50 * time.Millisecond}, srv.URL)
	if r.Online || r.Erro == nil {
		t.Errorf("esperava timeout, veio online=%v erro=%v", r.Online, r.Erro)
	}
}

func TestVerificaSitesMantemOrdem(t *testing.T) {
	ok := servidorComStatus(t, http.StatusOK)
	erro := servidorComStatus(t, http.StatusServiceUnavailable)
	sites := []string{ok.URL, erro.URL, ok.URL}

	resultados := verificaSites(&http.Client{Timeout: 2 * time.Second}, sites)

	if len(resultados) != len(sites) {
		t.Fatalf("esperava %d resultados, veio %d", len(sites), len(resultados))
	}
	for i, r := range resultados {
		if r.Site != sites[i] {
			t.Errorf("resultado %d: site %s, esperado %s", i, r.Site, sites[i])
		}
	}
	if !resultados[0].Online || resultados[1].Online || !resultados[2].Online {
		t.Errorf("status inesperados: %+v", resultados)
	}
}
