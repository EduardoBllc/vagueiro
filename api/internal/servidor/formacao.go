package servidor

import (
	"context"

	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

func (a api) ListarFormacoes(
	ctx context.Context, _ contrato.ListarFormacoesRequestObject,
) (contrato.ListarFormacoesResponseObject, error) {
	itens, err := listarItens(ctx, a.dados, (*consultas.Queries).ListarFormacoes, formacaoDoContrato)
	if err != nil {
		return nil, err
	}
	return contrato.ListarFormacoes200JSONResponse(itens), nil
}

func (a api) CriarFormacao(
	ctx context.Context, pedido contrato.CriarFormacaoRequestObject,
) (contrato.CriarFormacaoResponseObject, error) {
	dados, err := validarFormacao(pedido.Body)
	if err != nil {
		return nil, err
	}
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).CriarFormacao, consultas.CriarFormacaoParams{
		Curso:       dados.Curso,
		Instituicao: dados.Instituicao,
		Situacao:    dados.Situacao,
		Grau:        dados.Grau,
		Inicio:      dados.Inicio,
		Fim:         dados.Fim,
		Ativo:       ativoAoCriar(dados.Ativo),
	})
	if err != nil {
		return nil, err
	}
	return contrato.CriarFormacao201JSONResponse(formacaoDoContrato(&linha)), nil
}

func (a api) EditarFormacao(
	ctx context.Context, pedido contrato.EditarFormacaoRequestObject,
) (contrato.EditarFormacaoResponseObject, error) {
	dados, err := validarFormacao(pedido.Body)
	if err != nil {
		return nil, err
	}
	dados.ID = pedido.Id
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).EditarFormacao, dados)
	if err != nil {
		return nil, err
	}
	return contrato.EditarFormacao200JSONResponse(formacaoDoContrato(&linha)), nil
}

func (a api) RemoverFormacao(
	ctx context.Context, pedido contrato.RemoverFormacaoRequestObject,
) (contrato.RemoverFormacaoResponseObject, error) {
	if err := removerItem(ctx, a.dados, (*consultas.Queries).RemoverFormacao, pedido.Id); err != nil {
		return nil, err
	}
	return contrato.RemoverFormacao204Response{}, nil
}

func validarFormacao(dados *contrato.DadosDaFormacao) (consultas.EditarFormacaoParams, error) {
	var v validacao
	_, fim := v.periodo(&dados.Inicio, dados.Fim)
	validos := consultas.EditarFormacaoParams{
		Curso:       v.obrigatorio("curso", dados.Curso),
		Instituicao: v.obrigatorio("instituição", dados.Instituicao),
		Situacao:    *previsto(&v, "situação", &dados.Situacao),
		Grau:        previsto(&v, "grau", dados.Grau),
		Inicio:      v.obrigatorio("início", dados.Inicio),
		Fim:         fim,
		Ativo:       dados.Ativo,
	}
	return validos, v.erro()
}

func formacaoDoContrato(linha *consultas.Formacao) contrato.Formacao {
	return contrato.Formacao{
		Id:          linha.ID,
		Curso:       linha.Curso,
		Instituicao: linha.Instituicao,
		Situacao:    linha.Situacao,
		Grau:        linha.Grau,
		Inicio:      linha.Inicio,
		Fim:         linha.Fim,
		Ativo:       linha.Ativo,
	}
}
