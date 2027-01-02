import { Component, computed, inject, input } from '@angular/core';
import { Acao, Icone } from './acao';
import { Edicao, idDoBotao } from './edicao';

@Component({
  imports: [Acao],
  selector: 'app-editar',
  template: `
    <app-acao
      nome="Editar"
      [botaoId]="botaoId()"
      [icone]="Icone.editar"
      [rotulo]="rotulo()"
      (acionada)="edicao.abrir(chave())"
    />
  `,
})
export class Editar {
  protected readonly Icone = Icone;
  protected readonly edicao = inject(Edicao);

  readonly chave = input.required<string>();
  readonly rotulo = input.required<string>();

  protected readonly botaoId = computed(() => idDoBotao(this.chave()));
}
