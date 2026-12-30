// Package servidor monta as rotas HTTP da api.
package servidor

import (
	"io"
	"log/slog"
	"net/http"
)

// Novo devolve o handler com todas as rotas da api, que grava cada requisição em registro.
func Novo(registro *slog.Logger) http.Handler {
	rotas := http.NewServeMux()
	rotas.HandleFunc("GET /api/health", saude)
	return comRegistro(registro, rotas)
}

func saude(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// Falha aqui é a conexão que caiu: não há mais a quem responder.
	_, _ = io.WriteString(w, `{"status":"ok"}`)
}
