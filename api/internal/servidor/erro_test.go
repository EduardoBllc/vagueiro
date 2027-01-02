package servidor_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
	"github.com/EduardoBllc/vagueiro/api/internal/servidor"
)

const (
	hostDoApp       = "127.0.0.1:7070"
	enderecoDoApp   = "http://" + hostDoApp
	rotaSaude       = "/api/health"
	rotaInexistente = "/api/nada"
)

type apiQueFalha struct {
	contrato.StrictServerInterface

	falhar func() error
}

func (a apiQueFalha) ConsultarSaude(
	context.Context, contrato.ConsultarSaudeRequestObject,
) (contrato.ConsultarSaudeResponseObject, error) {
	return nil, a.falhar()
}

func conferirErro(t *testing.T, resposta *httptest.ResponseRecorder, status int) {
	t.Helper()
	if resposta.Code != status {
		t.Errorf("status = %d, esperado %d", resposta.Code, status)
	}
	if tipo := resposta.Header().Get("Content-Type"); tipo != "application/problem+json" {
		t.Errorf("Content-Type = %q", tipo)
	}
	var erro contrato.Erro
	if err := json.Unmarshal(resposta.Body.Bytes(), &erro); err != nil {
		t.Fatalf("corpo %q não é um erro: %v", resposta.Body, err)
	}
	if !erro.Type.Valid() || erro.Status != status || erro.Title != http.StatusText(status) || erro.Detail == "" {
		t.Errorf("erro fora do formato: %+v", erro)
	}
}

// RNF07, RNF26
func TestErroInesperadoResponde500ComStackTraceSoNoLog(t *testing.T) {
	const causa = "causa interna"
	casos := map[string]func() error{
		"erro devolvido": func() error { return errors.New(causa) },
		"panic":          func() error { panic(causa) },
	}
	for nome, falhar := range casos {
		t.Run(nome, func(t *testing.T) {
			var log bytes.Buffer
			resposta := httptest.NewRecorder()
			requisicao := httptest.NewRequestWithContext(t.Context(), http.MethodGet, enderecoDoApp+rotaSaude, nil)

			servidor.NovoCom(slog.New(slog.NewTextHandler(&log, nil)), apiQueFalha{falhar: falhar}).ServeHTTP(resposta, requisicao)

			corpo := resposta.Body.String()
			conferirErro(t, resposta, http.StatusInternalServerError)
			if strings.Contains(corpo, causa) || strings.Contains(corpo, "goroutine") {
				t.Errorf("a resposta expõe a causa: %s", corpo)
			}
			for _, trecho := range []string{causa, "goroutine", "level=ERROR", "status=500"} {
				if !strings.Contains(log.String(), trecho) {
					t.Errorf("log = %q, sem %q", log.String(), trecho)
				}
			}
		})
	}
}

// RNF26
func TestErroDeRotaSegueOFormatoDaApi(t *testing.T) {
	casos := map[string]struct {
		metodo  string
		caminho string
		status  int
		allow   string
	}{
		"rota inexistente":                       {http.MethodGet, rotaInexistente, http.StatusNotFound, ""},
		"rota inexistente com método de escrita": {http.MethodPost, rotaInexistente, http.StatusNotFound, ""},
		"método não aceito": {
			http.MethodPost, rotaSaude, http.StatusMethodNotAllowed, "GET, HEAD",
		},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			resposta := httptest.NewRecorder()
			requisicao := httptest.NewRequestWithContext(t.Context(), caso.metodo, enderecoDoApp+caso.caminho, nil)

			servidor.Novo(slog.New(slog.DiscardHandler), abrirBanco(t, t.TempDir()), fstest.MapFS{}).ServeHTTP(resposta, requisicao)

			conferirErro(t, resposta, caso.status)
			if allow := resposta.Header().Get("Allow"); allow != caso.allow {
				t.Errorf("Allow = %q, esperado %q", allow, caso.allow)
			}
		})
	}
}

// RNF25, RNF26
func TestRespostaAbortadaDePropositoNaoViraErroNoLog(t *testing.T) {
	var log bytes.Buffer
	abortar := func() error { panic(http.ErrAbortHandler) }
	app := httptest.NewServer(servidor.NovoCom(slog.New(slog.NewTextHandler(&log, nil)), apiQueFalha{falhar: abortar}))
	defer app.Close()
	requisicao, err := http.NewRequestWithContext(t.Context(), http.MethodGet, app.URL+rotaSaude, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	resposta, err := app.Client().Do(requisicao)

	if err == nil {
		_ = resposta.Body.Close()
		t.Errorf("status = %d, esperada a conexão abortada", resposta.StatusCode)
	}
	// Espera o servidor terminar de gravar o log.
	app.Close()
	if linhas := strings.Count(log.String(), "\n"); linhas != 1 || strings.Contains(log.String(), "level=ERROR") {
		t.Errorf("log = %q, esperada só a linha da requisição", log.String())
	}
}
