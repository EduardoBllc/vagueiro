package servidor

import (
	"context"

	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

func (a api) ListarCursos(
	ctx context.Context, _ contrato.ListarCursosRequestObject,
) (contrato.ListarCursosResponseObject, error) {
	itens, err := listarItens(ctx, a.dados, (*consultas.Queries).ListarCursos, cursoDoContrato)
	if err != nil {
		return nil, err
	}
	return contrato.ListarCursos200JSONResponse(itens), nil
}

func (a api) CriarCurso(
	ctx context.Context, pedido contrato.CriarCursoRequestObject,
) (contrato.CriarCursoResponseObject, error) {
	dados, err := validarCurso(pedido.Body)
	if err != nil {
		return nil, err
	}
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).CriarCurso, consultas.CriarCursoParams{
		Nome:         dados.Nome,
		Emissor:      dados.Emissor,
		Data:         dados.Data,
		CargaHoraria: dados.CargaHoraria,
		Link:         dados.Link,
		Ativo:        ativoAoCriar(dados.Ativo),
	})
	if err != nil {
		return nil, err
	}
	return contrato.CriarCurso201JSONResponse(cursoDoContrato(&linha)), nil
}

func (a api) EditarCurso(
	ctx context.Context, pedido contrato.EditarCursoRequestObject,
) (contrato.EditarCursoResponseObject, error) {
	dados, err := validarCurso(pedido.Body)
	if err != nil {
		return nil, err
	}
	dados.ID = pedido.Id
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).EditarCurso, dados)
	if err != nil {
		return nil, err
	}
	return contrato.EditarCurso200JSONResponse(cursoDoContrato(&linha)), nil
}

func (a api) RemoverCurso(
	ctx context.Context, pedido contrato.RemoverCursoRequestObject,
) (contrato.RemoverCursoResponseObject, error) {
	if err := removerItem(ctx, a.dados, (*consultas.Queries).RemoverCurso, pedido.Id); err != nil {
		return nil, err
	}
	return contrato.RemoverCurso204Response{}, nil
}

func validarCurso(dados *contrato.DadosDoCurso) (consultas.EditarCursoParams, error) {
	var v validacao
	data := opcional(dados.Data)
	v.mes("A data", data)
	if dados.CargaHoraria != nil && *dados.CargaHoraria < 1 {
		v.falhar("A carga horária precisa ser de pelo menos 1 hora.")
	}
	validos := consultas.EditarCursoParams{
		Nome:         v.obrigatorio("nome", dados.Nome),
		Emissor:      v.obrigatorio("emissor", dados.Emissor),
		Data:         data,
		CargaHoraria: dados.CargaHoraria,
		Link:         v.linkOpcional(dados.Link),
		Ativo:        dados.Ativo,
	}
	return validos, v.erro()
}

func cursoDoContrato(linha *consultas.Curso) contrato.Curso {
	return contrato.Curso{
		Id:           linha.ID,
		Nome:         linha.Nome,
		Emissor:      linha.Emissor,
		Data:         linha.Data,
		CargaHoraria: linha.CargaHoraria,
		Link:         linha.Link,
		Ativo:        linha.Ativo,
	}
}
