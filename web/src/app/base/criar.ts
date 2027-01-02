import { Component, computed, inject, input } from '@angular/core';
import { ButtonVariants, HlmButtonImports } from '@spartan-ng/helm/button';
import { Edicao, idDoBotao } from './edicao';

/** O botão que abre um formulário de criação; some enquanto ele está aberto. */
@Component({
  imports: [HlmButtonImports],
  selector: 'app-criar',
  template: `
    @if (edicao.aberta() !== chave()) {
      <button
        hlmBtn
        type="button"
        [id]="botaoId()"
        [variant]="variante()"
        (click)="edicao.abrir(chave())"
      >
        <ng-content />
      </button>
    }
  `,
})
export class Criar {
  protected readonly edicao = inject(Edicao);

  readonly chave = input.required<string>();
  readonly variante = input<ButtonVariants['variant']>('default');

  protected readonly botaoId = computed(() => idDoBotao(this.chave()));
}
