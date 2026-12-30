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
	return montar(registro, api{})
}

func montar(registro *slog.Logger, implementacao contrato.StrictServerInterface) http.Handler {
	e := erros{registro}
	rotas := http.NewServeMux()
	contrato.HandlerWithOptions(
		contrato.NewStrictHandlerWithOptions(implementacao, nil, contrato.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  e.requisicaoInvalida,
			ResponseErrorHandlerFunc: e.inesperado,
		}),
		contrato.StdHTTPServerOptions{BaseRouter: rotas, ErrorHandlerFunc: e.requisicaoInvalida},
	)
	return comRegistro(registro, comRecuperacao(e, comErroDeRota(e, rotas)))
}

func (api) ConsultarSaude(
	context.Context, contrato.ConsultarSaudeRequestObject,
) (contrato.ConsultarSaudeResponseObject, error) {
	return contrato.ConsultarSaude200JSONResponse{Status: contrato.SaudeStatusOk}, nil
}
