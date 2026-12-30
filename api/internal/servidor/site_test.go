package servidor_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/EduardoBllc/vagueiro/api/internal/servidor"
)

const (
	pagina   = "<app-root></app-root>"
	script   = "iniciar()"
	tipoHTML = "text/html; charset=utf-8"
)

func pedirAoApp(t *testing.T, metodo, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	web := fstest.MapFS{
		"index.html":   {Data: []byte(pagina)},
		"main-ABC.js":  {Data: []byte(script)},
		"midia/x.font": {Data: []byte("x")},
	}
	resposta := httptest.NewRecorder()
	requisicao := httptest.NewRequestWithContext(t.Context(), metodo, enderecoDoApp+caminho, nil)
	servidor.Novo(slog.New(slog.DiscardHandler), abrirBanco(t, t.TempDir()), web).ServeHTTP(resposta, requisicao)
	return resposta
}

// RNF01
func TestServeOWebNaMesmaPortaDaApi(t *testing.T) {
	casos := map[string]struct {
		caminho string
		corpo   string
		tipo    string
	}{
		"página inicial":        {"/", pagina, tipoHTML},
		"rota do Angular":       {"/vagas/12", pagina, tipoHTML},
		"pasta de arquivos":     {"/midia", pagina, tipoHTML},
		"nome parecido com api": {"/apis", pagina, tipoHTML},
		"arquivo do build":      {"/main-ABC.js", script, "text/javascript; charset=utf-8"},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			resposta := pedirAoApp(t, http.MethodGet, caso.caminho)

			if resposta.Code != http.StatusOK || resposta.Body.String() != caso.corpo {
				t.Errorf("resposta = %d %q, esperado 200 %q", resposta.Code, resposta.Body, caso.corpo)
			}
			if tipo := resposta.Header().Get("Content-Type"); tipo != caso.tipo {
				t.Errorf("Content-Type = %q, esperado %q", tipo, caso.tipo)
			}
		})
	}
}

// RNF01, RNF26
func TestErroForaDaApiTambemSegueOFormato(t *testing.T) {
	casos := map[string]struct {
		metodo  string
		caminho string
		status  int
	}{
		"arquivo de um build antigo": {http.MethodGet, "/main-ANTIGO.js", http.StatusNotFound},
		"api inexistente":            {http.MethodGet, rotaInexistente, http.StatusNotFound},
		"raiz da api":                {http.MethodGet, "/api", http.StatusNotFound},
		"escrita numa página":        {http.MethodPost, "/", http.StatusMethodNotAllowed},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			conferirErro(t, pedirAoApp(t, caso.metodo, caso.caminho), caso.status)
		})
	}
}
