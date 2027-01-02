import { Component, computed, inject, input } from '@angular/core';
import { DadosDaBase, Rota } from './dados-da-base';
import { REALIZACAO } from './definicoes/realizacao';
import { Dono, dono, donoDe } from './dono';
import { chaveDoItem, chaveDoNovo, Edicao } from './edicao';
import { Editar } from './editar';
import { Formulario } from './formulario';
import { Ressalvas } from './ressalvas';
import { Selo } from './selo';

/** As realizações de um item, editadas e criadas no lugar. */
@Component({
  imports: [Editar, Formulario, Ressalvas, Selo],
  selector: 'app-realizacoes',
  template: `
    @for (realizacao of realizacoes(); track realizacao.id) {
      @let chave = chaveDoItem(Rota.realizacoes, realizacao.id);
      @if (edicao.aberta() === chave) {
        <app-formulario
          class="rounded-md border"
          [ativo]="realizacao.ativo"
          [chave]="chave"
          [definicao]="REALIZACAO"
          [item]="realizacao"
          [itemId]="realizacao.id"
        />
      } @else {
        <div class="flex items-center justify-between gap-2 pl-3" data-linha>
          <p class="min-w-0 py-1.5 wrap-anywhere" [class.text-muted-foreground]="!realizacao.ativo">
            • {{ realizacao.texto }}
            @if (!realizacao.ativo) {
              <app-selo>Inativa</app-selo>
            }
          </p>
          <app-editar [chave]="chave" [rotulo]="'Editar realização: ' + realizacao.texto" />
        </div>
      }
      <app-ressalvas class="block pl-6" [dono]="dono(Dono.realizacao, realizacao.id)" />
    }
    @if (edicao.aberta() === chaveDoNovo(Rota.realizacoes, item())) {
      <app-formulario
        class="rounded-md border"
        [chave]="chaveDoNovo(Rota.realizacoes, item())"
        [definicao]="REALIZACAO"
        [dono]="item()"
      />
    }
  `,
})
export class Realizacoes {
  private readonly dados = inject(DadosDaBase);
  protected readonly edicao = inject(Edicao);

  protected readonly Dono = Dono;
  protected readonly REALIZACAO = REALIZACAO;
  protected readonly Rota = Rota;
  protected readonly chaveDoItem = chaveDoItem;
  protected readonly chaveDoNovo = chaveDoNovo;
  protected readonly dono = dono;

  /** O dono das realizações, como em donoDe. */
  readonly item = input.required<string>();

  protected readonly realizacoes = computed(() =>
    this.dados.conteudo.value().realizacoes.filter((feita) => donoDe(feita) === this.item()),
  );
}
