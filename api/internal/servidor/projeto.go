package servidor

import (
	"context"

	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

func (a api) ListarProjetos(
	ctx context.Context, _ contrato.ListarProjetosRequestObject,
) (contrato.ListarProjetosResponseObject, error) {
	itens, err := listarItens(ctx, a.dados, (*consultas.Queries).ListarProjetos, projetoDoContrato)
	if err != nil {
		return nil, err
	}
	return contrato.ListarProjetos200JSONResponse(itens), nil
}

func (a api) CriarProjeto(
	ctx context.Context, pedido contrato.CriarProjetoRequestObject,
) (contrato.CriarProjetoResponseObject, error) {
	dados, err := validarProjeto(pedido.Body)
	if err != nil {
		return nil, err
	}
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).CriarProjeto, consultas.CriarProjetoParams{
		Nome:          dados.Nome,
		Descricao:     dados.Descricao,
		Link:          dados.Link,
		Inicio:        dados.Inicio,
		Fim:           dados.Fim,
		ExperienciaID: dados.ExperienciaID,
		Ativo:         ativoAoCriar(dados.Ativo),
	})
	if err != nil {
		return nil, err
	}
	return contrato.CriarProjeto201JSONResponse(projetoDoContrato(&linha)), nil
}

func (a api) EditarProjeto(
	ctx context.Context, pedido contrato.EditarProjetoRequestObject,
) (contrato.EditarProjetoResponseObject, error) {
	dados, err := validarProjeto(pedido.Body)
	if err != nil {
		return nil, err
	}
	dados.ID = pedido.Id
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).EditarProjeto, dados)
	if err != nil {
		return nil, err
	}
	return contrato.EditarProjeto200JSONResponse(projetoDoContrato(&linha)), nil
}

func (a api) RemoverProjeto(
	ctx context.Context, pedido contrato.RemoverProjetoRequestObject,
) (contrato.RemoverProjetoResponseObject, error) {
	if err := removerItem(ctx, a.dados, (*consultas.Queries).RemoverProjeto, pedido.Id); err != nil {
		return nil, err
	}
	return contrato.RemoverProjeto204Response{}, nil
}

func validarProjeto(dados *contrato.DadosDoProjeto) (consultas.EditarProjetoParams, error) {
	var v validacao
	inicio, fim := v.periodo(dados.Inicio, dados.Fim)
	link := opcional(dados.Link)
	if link != nil {
		v.link("link", *link)
	}
	validos := consultas.EditarProjetoParams{
		Nome:          v.obrigatorio("nome", dados.Nome),
		Descricao:     v.obrigatorio("descrição", dados.Descricao),
		Link:          link,
		Inicio:        inicio,
		Fim:           fim,
		ExperienciaID: dados.ExperienciaId,
		Ativo:         dados.Ativo,
	}
	return validos, v.erro()
}

func projetoDoContrato(linha *consultas.Projeto) contrato.Projeto {
	return contrato.Projeto{
		Id:            linha.ID,
		Nome:          linha.Nome,
		Descricao:     linha.Descricao,
		Link:          linha.Link,
		Inicio:        linha.Inicio,
		Fim:           linha.Fim,
		ExperienciaId: linha.ExperienciaID,
		Ativo:         linha.Ativo,
	}
}
