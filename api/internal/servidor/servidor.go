// Package servidor monta as rotas HTTP da api.
package servidor

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

type api struct{}

// Novo devolve o handler com todas as rotas da api, que grava cada requisição em registro.
func Novo(registro *slog.Logger) http.Handler {
	return comRegistro(registro, contrato.Handler(contrato.NewStrictHandler(api{}, nil)))
}

func (api) ConsultarSaude(
	context.Context, contrato.ConsultarSaudeRequestObject,
) (contrato.ConsultarSaudeResponseObject, error) {
	return contrato.ConsultarSaude200JSONResponse{Status: contrato.SaudeStatusOk}, nil
}
