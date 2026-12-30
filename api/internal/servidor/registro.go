package servidor

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// comRegistro grava uma linha de log por requisição.
func comRegistro(registro *slog.Logger, proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		resposta := &respostaObservada{ResponseWriter: w}

		// Com defer, a resposta abortada por panic também gera a linha.
		defer func(ctx context.Context) {
			registro.LogAttrs(ctx, slog.LevelInfo, "requisição",
				slog.String("metodo", r.Method),
				atributoRota(r),
				slog.Int("status", resposta.statusFinal()),
				slog.Duration("duracao", time.Since(inicio)),
			)
		}(r.Context())
		proximo.ServeHTTP(resposta, r)
	})
}

// atributoRota usa o padrão da rota, e não a URL, que pode levar conteúdo da pessoa (RNF07).
func atributoRota(r *http.Request) slog.Attr {
	return slog.String("rota", r.Pattern[strings.Index(r.Pattern, " ")+1:])
}

type respostaObservada struct {
	http.ResponseWriter
	status int
}

func (r *respostaObservada) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap dá ao http.ResponseController acesso ao ResponseWriter original.
func (r *respostaObservada) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (r *respostaObservada) statusFinal() int {
	// Sem status final explícito, o net/http responde 200.
	if r.status < http.StatusOK {
		return http.StatusOK
	}
	return r.status
}
