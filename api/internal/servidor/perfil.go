package servidor

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

const detalhePerfilVazio = "O perfil ainda não foi preenchido."

func (a api) ConsultarPerfil(
	ctx context.Context, _ contrato.ConsultarPerfilRequestObject,
) (contrato.ConsultarPerfilResponseObject, error) {
	var perfil consultas.Perfil
	var links []string
	err := a.dados.Transacao(ctx, func(q *consultas.Queries) error {
		var err error
		if perfil, err = q.ConsultarPerfil(ctx); err != nil {
			return fmt.Errorf("consultar o perfil: %w", err)
		}
		if links, err = q.ListarLinksDoPerfil(ctx); err != nil {
			return fmt.Errorf("listar os links do perfil: %w", err)
		}
		return nil
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, recusa{http.StatusNotFound, detalhePerfilVazio}
	}
	if err != nil {
		return nil, fmt.Errorf("ler o perfil: %w", err)
	}
	return contrato.ConsultarPerfil200JSONResponse{
		Nome:     perfil.Nome,
		Titulo:   perfil.Titulo,
		Resumo:   perfil.Resumo,
		Email:    perfil.Email,
		Telefone: perfil.Telefone,
		Local:    perfil.Local,
		// O contrato exige a lista, e a nula sairia como null.
		Links: append([]string{}, links...),
	}, nil
}

func (a api) GravarPerfil(
	ctx context.Context, pedido contrato.GravarPerfilRequestObject,
) (contrato.GravarPerfilResponseObject, error) {
	var v validacao
	perfil := contrato.Perfil{
		Nome:     v.obrigatorio("nome", pedido.Body.Nome),
		Titulo:   opcional(pedido.Body.Titulo),
		Resumo:   opcional(pedido.Body.Resumo),
		Email:    v.email(pedido.Body.Email),
		Telefone: opcional(pedido.Body.Telefone),
		Local:    opcional(pedido.Body.Local),
		Links:    make([]string, 0, len(pedido.Body.Links)),
	}
	for posicao, link := range pedido.Body.Links {
		perfil.Links = append(perfil.Links, v.link(strconv.Itoa(posicao+1)+"º link", link))
	}
	if err := v.erro(); err != nil {
		return nil, err
	}

	err := a.dados.Transacao(ctx, func(q *consultas.Queries) error {
		return gravarPerfil(ctx, q, &perfil)
	})
	if err != nil {
		return nil, fmt.Errorf("substituir o perfil: %w", err)
	}
	return contrato.GravarPerfil200JSONResponse(perfil), nil
}

func gravarPerfil(ctx context.Context, q *consultas.Queries, perfil *contrato.Perfil) error {
	err := q.GravarPerfil(ctx, consultas.GravarPerfilParams{
		Nome:     perfil.Nome,
		Titulo:   perfil.Titulo,
		Resumo:   perfil.Resumo,
		Email:    perfil.Email,
		Telefone: perfil.Telefone,
		Local:    perfil.Local,
	})
	if err != nil {
		return fmt.Errorf("gravar o perfil: %w", err)
	}
	if err := q.RemoverLinksDoPerfil(ctx); err != nil {
		return fmt.Errorf("remover os links do perfil: %w", err)
	}
	for posicao, endereco := range perfil.Links {
		err := q.CriarLinkDoPerfil(ctx, consultas.CriarLinkDoPerfilParams{Posicao: int64(posicao), Endereco: endereco})
		if err != nil {
			return fmt.Errorf("gravar o link do perfil: %w", err)
		}
	}
	return nil
}
