import { Component, computed, inject } from '@angular/core';
import { Criar } from '../criar';
import { DadosDaBase, Rota } from '../dados-da-base';
import { PERFIL } from '../definicoes/perfil';
import { Dono, dono } from '../dono';
import { chaveDoNovo, Edicao } from '../edicao';
import { Editar } from '../editar';
import { Formulario } from '../formulario';
import { Ressalvas } from '../ressalvas';

@Component({
  imports: [Criar, Editar, Formulario, Ressalvas],
  selector: 'app-perfil',
  templateUrl: './perfil.html',
})
export class Perfil {
  private readonly dados = inject(DadosDaBase);
  readonly edicao = inject(Edicao);

  protected readonly PERFIL = PERFIL;
  protected readonly CHAVE: string = Rota.perfil;
  protected readonly DONO = dono(Dono.perfil, true);
  protected readonly CHAVE_DA_RESSALVA = chaveDoNovo(Rota.ressalvas, this.DONO);

  protected readonly perfil = computed(() => this.dados.conteudo.value().perfil);
  protected readonly preenchido = computed(() => {
    const perfil = this.perfil();
    const valores = PERFIL.valores(perfil ?? undefined, '');
    return PERFIL.campos.map(({ chave, rotulo }) => ({ rotulo, valor: valores[chave] }));
  });
}
