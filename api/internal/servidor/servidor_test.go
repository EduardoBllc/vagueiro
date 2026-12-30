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

	servidor.Novo().ServeHTTP(resposta, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if resposta.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado %d", resposta.Code, http.StatusOK)
	}
	var corpo struct{ Status string }
	if err := json.Unmarshal(resposta.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é JSON: %v", err)
	}
	if corpo.Status != "ok" {
		t.Errorf("status no corpo = %q, esperado %q", corpo.Status, "ok")
	}
}
