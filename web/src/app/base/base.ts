import { Component, computed, inject } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { HlmButtonImports } from '@spartan-ng/helm/button';
import { mensagemDe } from '../erro/avisar-erro';
import { DadosDaBase } from './dados-da-base';
import { Edicao, ID_DO_CONTEUDO } from './edicao';

@Component({
  host: { class: 'block h-full' },
  imports: [HlmButtonImports, RouterLink, RouterLinkActive, RouterOutlet],
  providers: [DadosDaBase, Edicao],
  selector: 'app-base',
  templateUrl: './base.html',
})
export class Base {
  protected readonly dados = inject(DadosDaBase);

  protected readonly ID_DO_CONTEUDO = ID_DO_CONTEUDO;
  protected readonly falha = computed(() => {
    const erro = this.dados.conteudo.error();
    return erro && mensagemDe(erro);
  });
  protected readonly menu = computed(() => {
    const { experiencias, perfil } = this.dados.conteudo.value();
    return [
      { rota: 'perfil', nome: 'Perfil', quantos: null, nota: perfil ? '' : 'Não preenchido' },
      {
        rota: 'experiencias',
        nome: 'Experiências',
        quantos: experiencias.length,
        nota: notaDe(experiencias, 'inativa'),
      },
    ];
  });
}

function notaDe(itens: readonly { ativo: boolean }[], inativo: string): string {
  if (itens.length === 0) {
    return 'Nada cadastrado';
  }
  const inativos = itens.filter(({ ativo }) => !ativo).length;
  return inativos === 0 ? '' : `${String(inativos)} ${inativo}${inativos > 1 ? 's' : ''}`;
}
