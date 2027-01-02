import { Component, input, output } from '@angular/core';
import { NgIcon, provideIcons } from '@ng-icons/core';
import { lucideEye, lucideEyeOff, lucidePencil, lucideTrash2 } from '@ng-icons/lucide';
import { HlmButtonImports } from '@spartan-ng/helm/button';
import { HlmTooltipImports } from '@spartan-ng/helm/tooltip';

export enum Icone {
  editar = 'lucidePencil',
  inativar = 'lucideEyeOff',
  reativar = 'lucideEye',
  remover = 'lucideTrash2',
}

/** Ação comum sobre um item: só o ícone, com o nome na dica e para o leitor de tela (RNF31). */
@Component({
  imports: [HlmButtonImports, HlmTooltipImports, NgIcon],
  providers: [provideIcons({ lucideEye, lucideEyeOff, lucidePencil, lucideTrash2 })],
  selector: 'app-acao',
  template: `
    <button
      hlmBtn
      size="icon"
      type="button"
      variant="ghost"
      [attr.aria-label]="rotulo() || nome()"
      [class]="icone() === Icone.remover ? 'text-destructive!' : ''"
      [hlmTooltip]="nome()"
      [id]="botaoId()"
      (click)="acionada.emit()"
    >
      <ng-icon [name]="icone()" />
    </button>
  `,
})
export class Acao {
  protected readonly Icone = Icone;

  readonly icone = input.required<Icone>();
  readonly nome = input.required<string>();
  /** O nome completo para o leitor de tela, quando a página repete a ação em vários itens. */
  readonly rotulo = input('');
  readonly botaoId = input('');

  readonly acionada = output();
}
