import { Component, computed, inject } from '@angular/core';
import { Criar } from '../criar';
import { DadosDaBase, Experiencia, Rota } from '../dados-da-base';
import { EXPERIENCIA, ROTULO_DA_MODALIDADE, ROTULO_DO_CONTRATO } from '../definicoes/experiencia';
import { Dono, dono } from '../dono';
import { chaveDoItem, chaveDoNovo, Edicao } from '../edicao';
import { Editar } from '../editar';
import { Formulario } from '../formulario';
import { mesPorExtenso } from '../mes';
import { Realizacoes } from '../realizacoes';
import { Ressalvas } from '../ressalvas';
import { Selo } from '../selo';

@Component({
  imports: [Criar, Editar, Formulario, Realizacoes, Ressalvas, Selo],
  selector: 'app-experiencias',
  templateUrl: './experiencias.html',
})
export class Experiencias {
  private readonly dados = inject(DadosDaBase);
  readonly edicao = inject(Edicao);

  protected readonly EXPERIENCIA = EXPERIENCIA;
  protected readonly CHAVE_DO_NOVO = chaveDoNovo(Rota.experiencias);
  protected readonly chaveDoNovo = chaveDoNovo;
  protected readonly Rota = Rota;

  protected readonly experiencias = computed(() =>
    this.dados.conteudo.value().experiencias.map((item) => ({
      item,
      chave: chaveDoItem(Rota.experiencias, item.id),
      dono: dono(Dono.experiencia, item.id),
      resumo: resumoDa(item),
    })),
  );
}

function resumoDa({ empresa, inicio, fim, contrato, modalidade, local }: Experiencia): string {
  return [
    empresa,
    `${mesPorExtenso(inicio)} ${fim ? `a ${mesPorExtenso(fim)}` : 'até hoje'}`,
    contrato && ROTULO_DO_CONTRATO[contrato],
    modalidade && ROTULO_DA_MODALIDADE[modalidade],
    local,
  ]
    .filter(Boolean)
    .join(' · ');
}
