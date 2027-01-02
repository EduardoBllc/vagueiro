package servidor

import (
	"context"

	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

func (a api) ListarRealizacoes(
	ctx context.Context, _ contrato.ListarRealizacoesRequestObject,
) (contrato.ListarRealizacoesResponseObject, error) {
	itens, err := listarItens(ctx, a.dados, (*consultas.Queries).ListarRealizacoes, realizacaoDoContrato)
	if err != nil {
		return nil, err
	}
	return contrato.ListarRealizacoes200JSONResponse(itens), nil
}

func (a api) CriarRealizacao(
	ctx context.Context, pedido contrato.CriarRealizacaoRequestObject,
) (contrato.CriarRealizacaoResponseObject, error) {
	dados, err := validarRealizacao(pedido.Body)
	if err != nil {
		return nil, err
	}
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).CriarRealizacao, consultas.CriarRealizacaoParams{
		Texto:         dados.Texto,
		ExperienciaID: dados.ExperienciaID,
		ProjetoID:     dados.ProjetoID,
		Ativo:         ativoAoCriar(dados.Ativo),
	})
	if err != nil {
		return nil, err
	}
	return contrato.CriarRealizacao201JSONResponse(realizacaoDoContrato(&linha)), nil
}

func (a api) EditarRealizacao(
	ctx context.Context, pedido contrato.EditarRealizacaoRequestObject,
) (contrato.EditarRealizacaoResponseObject, error) {
	dados, err := validarRealizacao(pedido.Body)
	if err != nil {
		return nil, err
	}
	dados.ID = pedido.Id
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).EditarRealizacao, dados)
	if err != nil {
		return nil, err
	}
	return contrato.EditarRealizacao200JSONResponse(realizacaoDoContrato(&linha)), nil
}

func (a api) RemoverRealizacao(
	ctx context.Context, pedido contrato.RemoverRealizacaoRequestObject,
) (contrato.RemoverRealizacaoResponseObject, error) {
	if err := removerItem(ctx, a.dados, (*consultas.Queries).RemoverRealizacao, pedido.Id); err != nil {
		return nil, err
	}
	return contrato.RemoverRealizacao204Response{}, nil
}

func validarRealizacao(dados *contrato.DadosDaRealizacao) (consultas.EditarRealizacaoParams, error) {
	var v validacao
	if (dados.ExperienciaId == nil) == (dados.ProjetoId == nil) {
		v.falhar("Ligue a realização a uma experiência ou a um projeto, e só a um deles.")
	}
	validos := consultas.EditarRealizacaoParams{
		Texto:         v.obrigatorio("texto", dados.Texto),
		ExperienciaID: dados.ExperienciaId,
		ProjetoID:     dados.ProjetoId,
		Ativo:         dados.Ativo,
	}
	return validos, v.erro()
}

func realizacaoDoContrato(linha *consultas.Realizacao) contrato.Realizacao {
	return contrato.Realizacao{
		Id:            linha.ID,
		Texto:         linha.Texto,
		ExperienciaId: linha.ExperienciaID,
		ProjetoId:     linha.ProjetoID,
		Ativo:         linha.Ativo,
	}
}
