package servidor

import (
	"context"

	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

func (a api) ListarExperiencias(
	ctx context.Context, _ contrato.ListarExperienciasRequestObject,
) (contrato.ListarExperienciasResponseObject, error) {
	itens, err := listarItens(ctx, a.dados, (*consultas.Queries).ListarExperiencias, experienciaDoContrato)
	if err != nil {
		return nil, err
	}
	return contrato.ListarExperiencias200JSONResponse(itens), nil
}

func (a api) CriarExperiencia(
	ctx context.Context, pedido contrato.CriarExperienciaRequestObject,
) (contrato.CriarExperienciaResponseObject, error) {
	dados, err := validarExperiencia(pedido.Body)
	if err != nil {
		return nil, err
	}
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).CriarExperiencia, consultas.CriarExperienciaParams{
		Cargo:      dados.Cargo,
		Empresa:    dados.Empresa,
		Inicio:     dados.Inicio,
		Fim:        dados.Fim,
		Descricao:  dados.Descricao,
		Contrato:   dados.Contrato,
		Modalidade: dados.Modalidade,
		Local:      dados.Local,
		Ativo:      ativoAoCriar(dados.Ativo),
	})
	if err != nil {
		return nil, err
	}
	return contrato.CriarExperiencia201JSONResponse(experienciaDoContrato(&linha)), nil
}

func (a api) EditarExperiencia(
	ctx context.Context, pedido contrato.EditarExperienciaRequestObject,
) (contrato.EditarExperienciaResponseObject, error) {
	dados, err := validarExperiencia(pedido.Body)
	if err != nil {
		return nil, err
	}
	dados.ID = pedido.Id
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).EditarExperiencia, dados)
	if err != nil {
		return nil, err
	}
	return contrato.EditarExperiencia200JSONResponse(experienciaDoContrato(&linha)), nil
}

func (a api) RemoverExperiencia(
	ctx context.Context, pedido contrato.RemoverExperienciaRequestObject,
) (contrato.RemoverExperienciaResponseObject, error) {
	if err := removerItem(ctx, a.dados, (*consultas.Queries).RemoverExperiencia, pedido.Id); err != nil {
		return nil, err
	}
	return contrato.RemoverExperiencia204Response{}, nil
}

func validarExperiencia(dados *contrato.DadosDaExperiencia) (consultas.EditarExperienciaParams, error) {
	var v validacao
	_, fim := v.periodo(&dados.Inicio, dados.Fim)
	validos := consultas.EditarExperienciaParams{
		Cargo:      v.obrigatorio("cargo", dados.Cargo),
		Empresa:    v.obrigatorio("empresa", dados.Empresa),
		Inicio:     v.obrigatorio("início", dados.Inicio),
		Fim:        fim,
		Descricao:  opcional(dados.Descricao),
		Contrato:   previsto(&v, "contrato", dados.Contrato),
		Modalidade: previsto(&v, "modalidade", dados.Modalidade),
		Local:      opcional(dados.Local),
		Ativo:      dados.Ativo,
	}
	return validos, v.erro()
}

func experienciaDoContrato(linha *consultas.Experiencia) contrato.Experiencia {
	return contrato.Experiencia{
		Id:         linha.ID,
		Cargo:      linha.Cargo,
		Empresa:    linha.Empresa,
		Inicio:     linha.Inicio,
		Fim:        linha.Fim,
		Descricao:  linha.Descricao,
		Contrato:   linha.Contrato,
		Modalidade: linha.Modalidade,
		Local:      linha.Local,
		Ativo:      linha.Ativo,
	}
}
