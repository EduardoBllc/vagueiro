import { afterNextRender, DOCUMENT, inject, Injectable, Injector, signal } from '@angular/core';
import { Rota } from './dados-da-base';

export const ID_DO_CONTEUDO = 'conteudo';

interface Espera {
  readonly descartar: () => void;
  readonly continuar: () => void;
}

/** Qual formulário está aberto na página, um por vez, e a pergunta antes de perder o digitado. */
@Injectable()
export class Edicao {
  private readonly documento = inject(DOCUMENT);
  private readonly injector = inject(Injector);

  private readonly _aberta = signal<string | null>(null);
  private readonly _espera = signal<Espera | null>(null);

  readonly aberta = this._aberta.asReadonly();
  readonly espera = this._espera.asReadonly();
  readonly suja = signal(false);
  /** Altura da linha que o formulário substitui, de onde a abertura parte. */
  readonly alturaInicial = signal(0);

  abrir(chave: string): void {
    this.sePuder(() => {
      const linha = this.botao(chave)?.closest<HTMLElement>('[data-linha]');
      this.alturaInicial.set(linha?.offsetHeight ?? 0);
      this.limpar();
      this._aberta.set(chave);
    });
  }

  /** Fecha e devolve o foco ao botão que abre a chave dada ou, se ele não existe, ao conteúdo. */
  fechar(chave: string): void {
    this.limpar();
    afterNextRender(
      () => {
        (this.botao(chave) ?? this.documento.getElementById(ID_DO_CONTEUDO))?.focus();
      },
      { injector: this.injector },
    );
  }

  sePuder(acao: () => void): void {
    this.perguntar({ descartar: acao, continuar: () => undefined });
  }

  podeSair(): Promise<boolean> {
    return new Promise((responder) => {
      this.perguntar({
        descartar: () => {
          this.limpar();
          responder(true);
        },
        continuar: () => {
          responder(false);
        },
      });
    });
  }

  descartar(): void {
    const espera = this._espera();
    this._espera.set(null);
    this.suja.set(false);
    espera?.descartar();
  }

  continuar(): void {
    this._espera()?.continuar();
    this._espera.set(null);
  }

  private perguntar(espera: Espera): void {
    this.continuar();
    if (this.suja()) {
      this._espera.set(espera);
    } else {
      espera.descartar();
    }
  }

  private limpar(): void {
    this._aberta.set(null);
    this._espera.set(null);
    this.suja.set(false);
  }

  private botao(chave: string): HTMLElement | null {
    return this.documento.getElementById(idDoBotao(chave));
  }
}

export function chaveDoItem(rota: Rota, id: number): string {
  return `${rota}:${String(id)}`;
}

export function chaveDoNovo(rota: Rota, dono = ''): string {
  return `${rota}:novo:${dono}`;
}

export function idDoBotao(chave: string): string {
  return `abrir-${chave}`;
}
