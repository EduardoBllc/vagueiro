package servidor_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/EduardoBllc/vagueiro/api/internal/servidor"
)

func pedirSaude(t *testing.T, host string, origens []string) *httptest.ResponseRecorder {
	t.Helper()
	resposta := httptest.NewRecorder()
	requisicao := httptest.NewRequestWithContext(t.Context(), http.MethodGet, rotaSaude, nil)
	requisicao.Host = host
	requisicao.Header["Origin"] = origens
	servidor.Novo(slog.New(slog.DiscardHandler), abrirBanco(t, t.TempDir()), fstest.MapFS{}).ServeHTTP(resposta, requisicao)
	return resposta
}

// RNF05
func TestAtendeAPropriaPagina(t *testing.T) {
	casos := map[string]struct {
		host    string
		origens []string
	}{
		"sem origem":           {hostDoApp, nil},
		"origem do app":        {hostDoApp, []string{enderecoDoApp}},
		"localhost":            {"localhost:7070", []string{"http://localhost:7070"}},
		"porta padrão do http": {"127.0.0.1", []string{"http://127.0.0.1"}},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			resposta := pedirSaude(t, caso.host, caso.origens)

			if resposta.Code != http.StatusOK {
				t.Errorf("status = %d, esperado 200", resposta.Code)
			}
		})
	}
}

// RNF05, RNF26
func TestRecusaHostEOrigemDeFora(t *testing.T) {
	casos := map[string]struct {
		host    string
		origens []string
	}{
		"origem de outro site":         {hostDoApp, []string{"https://exemplo.com"}},
		"origem opaca":                 {hostDoApp, []string{"null"}},
		"outro app da máquina":         {hostDoApp, []string{"http://127.0.0.1:3000"}},
		"mais de uma origem":           {hostDoApp, []string{enderecoDoApp, "https://exemplo.com"}},
		"domínio apontado para cá":     {"exemplo.com:7070", []string{"http://exemplo.com:7070"}},
		"domínio que imita o endereço": {"127.0.0.1.exemplo.com:7070", nil},
		"sem host":                     {"", nil},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			conferirErro(t, pedirSaude(t, caso.host, caso.origens), http.StatusForbidden)
		})
	}
}
