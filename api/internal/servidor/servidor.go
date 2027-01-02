// Package servidor monta as rotas HTTP da api e do web.
package servidor

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/EduardoBllc/vagueiro/api/internal/banco"
	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

type api struct {
	registro *slog.Logger
	dados    *banco.Banco
}

// Novo devolve o handler com as rotas da api e os arquivos do web, que grava cada requisição em registro.
func Novo(registro *slog.Logger, dados *banco.Banco, web fs.FS) http.Handler {
	return montar(registro, web, api{registro, dados})
}

func montar(registro *slog.Logger, web fs.FS, implementacao contrato.StrictServerInterface) http.Handler {
	e := erros{registro}
	rotas := http.NewServeMux()
	contrato.HandlerWithOptions(
		contrato.NewStrictHandlerWithOptions(implementacao, nil, contrato.StrictHTTPServerOptions{
			RequestErrorHandlerFunc:  e.requisicaoInvalida,
			ResponseErrorHandlerFunc: e.falhaDaOperacao,
		}),
		contrato.StdHTTPServerOptions{BaseRouter: rotas, ErrorHandlerFunc: e.requisicaoInvalida},
	)
	app := separar(comErroDeRota(e, rotas), novoSite(e, web))
	return comRegistro(registro, comRecuperacao(e, comOrigemLocal(e, app)))
}

func (a api) ConsultarSaude(
	ctx context.Context, _ contrato.ConsultarSaudeRequestObject,
) (contrato.ConsultarSaudeResponseObject, error) {
	if err := a.dados.Verificar(ctx); err != nil {
		a.registro.LogAttrs(ctx, slog.LevelError, "banco fora do ar", slog.Any("erro", err))
		return contrato.ConsultarSaude503ApplicationProblemPlusJSONResponse{
			ErroApplicationProblemPlusJSONResponse: contrato.ErroApplicationProblemPlusJSONResponse(
				novoErro(http.StatusServiceUnavailable, detalheBancoForaDoAr),
			),
		}, nil
	}
	return contrato.ConsultarSaude200JSONResponse{Status: contrato.SaudeStatusOk}, nil
}
