// Package servidor monta as rotas HTTP da api e do web.
package servidor

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

type api struct{}

// Novo devolve o handler com as rotas da api e os arquivos do web, que grava cada requisição em registro.
func Novo(registro *slog.Logger, web fs.FS) http.Handler {
	return montar(registro, web, api{})
}

func montar(registro *slog.Logger, web fs.FS, implementacao contrato.StrictServerInterface) http.Handler {
	e := erros{registro}
	rotas := http.NewServeMux()
	contrato.HandlerWithOptions(
		contrato.NewStrictHandlerWithOptions(implementacao, nil, contrato.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  e.requisicaoInvalida,
			ResponseErrorHandlerFunc: e.inesperado,
		}),
		contrato.StdHTTPServerOptions{BaseRouter: rotas, ErrorHandlerFunc: e.requisicaoInvalida},
	)
	app := separar(comErroDeRota(e, rotas), novoSite(e, web))
	return comRegistro(registro, comRecuperacao(e, comOrigemLocal(e, app)))
}

func (api) ConsultarSaude(
	context.Context, contrato.ConsultarSaudeRequestObject,
) (contrato.ConsultarSaudeResponseObject, error) {
	return contrato.ConsultarSaude200JSONResponse{Status: contrato.SaudeStatusOk}, nil
}
