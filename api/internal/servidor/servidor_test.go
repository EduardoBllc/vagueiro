package servidor_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/EduardoBllc/vagueiro/api/internal/servidor"
)

func TestSaudeRespondeOk(t *testing.T) {
	resposta := httptest.NewRecorder()
	requisicao := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/health", nil)

	servidor.Novo().ServeHTTP(resposta, requisicao)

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
