package servidor

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

const (
	detalheRequisicaoInvalida = "A requisição não está no formato esperado."
	detalheRotaInexistente    = "Este endereço não existe."
	detalheMetodoNaoAceito    = "Este endereço não aceita esta operação."
	detalheOrigemRecusada     = "O vagueiro só atende a própria página, em http://127.0.0.1 ou http://localhost."
	detalheBancoForaDoAr      = "O banco de dados não está acessível. Os detalhes estão no log do vagueiro."
	detalheInesperado         = "Ocorreu um erro inesperado. Os detalhes estão no log do vagueiro."
)

// erros responde no formato da api e registra o que a pessoa não deve ver.
type erros struct {
	registro *slog.Logger
}

func (e erros) responder(w http.ResponseWriter, r *http.Request, status int, detalhe string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(novoErro(status, detalhe))
	if err != nil {
		e.registro.LogAttrs(r.Context(), slog.LevelWarn, "resposta de erro não enviada", slog.Any("erro", err))
	}
}

func novoErro(status int, detalhe string) contrato.Erro {
	return contrato.Erro{
		Type:   contrato.ErroTypeAboutBlank,
		Title:  http.StatusText(status),
		Status: status,
		Detail: detalhe,
	}
}

// requisicaoInvalida omite a causa, que pode citar o conteúdo enviado (RNF07).
func (e erros) requisicaoInvalida(w http.ResponseWriter, r *http.Request, _ error) {
	e.responder(w, r, http.StatusBadRequest, detalheRequisicaoInvalida)
}

// falhaDaOperacao separa o que a pessoa pode corrigir do erro inesperado.
func (e erros) falhaDaOperacao(w http.ResponseWriter, r *http.Request, err error) {
	if recusada, ok := errors.AsType[recusa](err); ok {
		e.responder(w, r, recusada.status, recusada.detalhe)
		return
	}
	e.inesperado(w, r, err)
}

// inesperado grava a causa inteira: mensagem de erro e valor de panic nunca podem levar conteúdo da
// pessoa nem credencial (RNF07).
func (e erros) inesperado(w http.ResponseWriter, r *http.Request, causa error) {
	e.registro.LogAttrs(r.Context(), slog.LevelError, "erro inesperado",
		slog.String("metodo", r.Method),
		atributoRota(r),
		slog.Any("erro", causa),
		slog.String("stack", string(debug.Stack())),
	)
	e.responder(w, r, http.StatusInternalServerError, detalheInesperado)
}

// comRecuperacao transforma panic em resposta de erro inesperado.
func comRecuperacao(e erros, proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			causa := recover()
			if causa == nil {
				return
			}
			// Panic com que o net/http aborta uma resposta de propósito.
			if err, ok := causa.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(causa)
			}
			e.inesperado(w, r, fmt.Errorf("panic: %v", causa))
		}()
		proximo.ServeHTTP(w, r)
	})
}

// comErroDeRota põe no formato da api os erros que o ServeMux responde em texto puro.
func comErroDeRota(e erros, rotas *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, padrao := rotas.Handler(r); padrao == "" {
			rotas.ServeHTTP(respostaSemRota{w, r, e}, r)
			return
		}
		rotas.ServeHTTP(w, r)
	})
}

type respostaSemRota struct {
	http.ResponseWriter
	requisicao *http.Request
	erros      erros
}

func (r respostaSemRota) WriteHeader(status int) {
	switch status {
	case http.StatusNotFound:
		r.erros.responder(r.ResponseWriter, r.requisicao, status, detalheRotaInexistente)
	case http.StatusMethodNotAllowed:
		r.erros.responder(r.ResponseWriter, r.requisicao, status, detalheMetodoNaoAceito)
	default:
		// O ServeMux também redireciona caminhos como /api//nada.
		r.ResponseWriter.WriteHeader(status)
	}
}

// Write descarta o texto do ServeMux: o corpo já saiu no WriteHeader.
func (respostaSemRota) Write(corpo []byte) (int, error) {
	return len(corpo), nil
}
