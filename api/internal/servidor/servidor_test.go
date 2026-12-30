package servidor_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/EduardoBllc/vagueiro/api/internal/banco"
	"github.com/EduardoBllc/vagueiro/api/internal/servidor"
)

func abrirBanco(t *testing.T, pasta string) *banco.Banco {
	t.Helper()
	dados, err := banco.Abrir(t.Context(), pasta)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := dados.Fechar(); err != nil {
			t.Error(err)
		}
	})
	return dados
}

// RF19
func TestSaudeRespondeOk(t *testing.T) {
	resposta := httptest.NewRecorder()
	requisicao := httptest.NewRequestWithContext(t.Context(), http.MethodGet, enderecoDoApp+rotaSaude, nil)

	servidor.Novo(slog.New(slog.DiscardHandler), abrirBanco(t, t.TempDir()), fstest.MapFS{}).ServeHTTP(resposta, requisicao)

	if resposta.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado %d", resposta.Code, http.StatusOK)
	}
	var corpo struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(resposta.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é JSON: %v", err)
	}
	if corpo.Status != "ok" {
		t.Errorf("status no corpo = %q, esperado %q", corpo.Status, "ok")
	}
}

// RF19, RNF26
func TestSaudeResponde503ComOBancoForaDoAr(t *testing.T) {
	pasta := filepath.Join(t.TempDir(), "dados")
	if err := os.Mkdir(pasta, 0o700); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	app := servidor.Novo(slog.New(slog.NewTextHandler(&log, nil)), abrirBanco(t, pasta), fstest.MapFS{})
	if err := os.Rename(pasta, pasta+"-movida"); err != nil {
		t.Fatal(err)
	}
	resposta := httptest.NewRecorder()

	app.ServeHTTP(resposta, httptest.NewRequestWithContext(t.Context(), http.MethodGet, enderecoDoApp+rotaSaude, nil))

	conferirErro(t, resposta, http.StatusServiceUnavailable)
	if corpo := resposta.Body.String(); !strings.Contains(corpo, "banco de dados") || strings.Contains(corpo, pasta) {
		t.Errorf("corpo = %s, esperado que cite o banco sem mostrar o caminho", corpo)
	}
	if !strings.Contains(log.String(), "level=ERROR") || !strings.Contains(log.String(), pasta) {
		t.Errorf("log = %q, sem a causa", log.String())
	}
}

// RNF07, RNF25
func TestCadaRequisicaoGeraUmaLinhaDeLog(t *testing.T) {
	casos := map[string]struct {
		metodo  string
		caminho string
		campos  []string
	}{
		"rota existente":   {http.MethodGet, "/api/health", []string{"metodo=GET", "rota=/api/health", "status=200", "duracao="}},
		"HEAD em rota GET": {http.MethodHead, "/api/health", []string{"metodo=HEAD", "rota=/api/health", "status=200"}},
		"rota inexistente": {http.MethodGet, rotaInexistente, []string{"metodo=GET", "status=404", "duracao="}},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			var saida bytes.Buffer
			requisicao := httptest.NewRequestWithContext(t.Context(), caso.metodo, enderecoDoApp+caso.caminho+"?q=privado", nil)

			servidor.Novo(slog.New(slog.NewTextHandler(&saida, nil)), abrirBanco(t, t.TempDir()), fstest.MapFS{}).ServeHTTP(httptest.NewRecorder(), requisicao)

			linha := saida.String()
			if strings.Count(linha, "\n") != 1 {
				t.Fatalf("log = %q, esperada uma linha", linha)
			}
			for _, campo := range caso.campos {
				if !strings.Contains(linha, campo) {
					t.Errorf("log = %q, sem %q", linha, campo)
				}
			}
			if strings.Contains(linha, "privado") {
				t.Errorf("log = %q, mostra a query", linha)
			}
		})
	}
}
