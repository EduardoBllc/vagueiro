import { Component, computed, inject, input } from '@angular/core';
import { DadosDaBase, Rota } from './dados-da-base';
import { RESSALVA } from './definicoes/ressalva';
import { donoDe } from './dono';
import { chaveDoItem, chaveDoNovo, Edicao } from './edicao';
import { Editar } from './editar';
import { Formulario } from './formulario';

/** As ressalvas de um item, editadas e criadas no lugar. */
@Component({
  imports: [Editar, Formulario],
  selector: 'app-ressalvas',
  template: `
    @for (ressalva of ressalvas(); track ressalva.id) {
      @let chave = chaveDoItem(Rota.ressalvas, ressalva.id);
      @if (edicao.aberta() === chave) {
        <app-formulario
          class="rounded-md border"
          [chave]="chave"
          [definicao]="RESSALVA"
          [item]="ressalva"
          [itemId]="ressalva.id"
        />
      } @else {
        <div
          class="mb-1 flex items-center justify-between gap-2 rounded-md bg-amber-500/15 pl-3"
          data-linha
        >
          <p class="min-w-0 py-1.5 wrap-anywhere"><b>Ressalva:</b> {{ ressalva.texto }}</p>
          <app-editar [chave]="chave" [rotulo]="'Editar ressalva: ' + ressalva.texto" />
        </div>
      }
    }
    @if (edicao.aberta() === chaveDoNovo(Rota.ressalvas, dono())) {
      <app-formulario
        class="rounded-md border"
        [chave]="chaveDoNovo(Rota.ressalvas, dono())"
        [definicao]="RESSALVA"
        [dono]="dono()"
      />
    }
  `,
})
export class Ressalvas {
  private readonly dados = inject(DadosDaBase);
  protected readonly edicao = inject(Edicao);

  protected readonly RESSALVA = RESSALVA;
  protected readonly Rota = Rota;
  protected readonly chaveDoItem = chaveDoItem;
  protected readonly chaveDoNovo = chaveDoNovo;

  readonly dono = input.required<string>();

  protected readonly ressalvas = computed(() =>
    this.dados.conteudo.value().ressalvas.filter((ressalva) => donoDe(ressalva) === this.dono()),
  );
}
