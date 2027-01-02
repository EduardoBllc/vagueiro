import {
  afterNextRender,
  Component,
  computed,
  ElementRef,
  inject,
  input,
  linkedSignal,
  signal,
} from '@angular/core';
import { toast } from '@spartan-ng/brain/sonner';
import { HlmButtonImports } from '@spartan-ng/helm/button';
import { HlmInputImports } from '@spartan-ng/helm/input';
import { HlmLabelImports } from '@spartan-ng/helm/label';
import { HlmTextareaImports } from '@spartan-ng/helm/textarea';
import { Observable } from 'rxjs';
import { mensagemDe } from '../erro/avisar-erro';
import { Acao, Icone } from './acao';
import { DadosDaBase } from './dados-da-base';
import { Campo, Definicao, Opcao, TipoDeCampo } from './definicoes/definicao';
import { dono, donoDe } from './dono';
import { chaveDoItem, Edicao } from './edicao';
import { FocoAoSurgir } from './foco-ao-surgir';
import { lerMes } from './mes';

/** Cria ou edita um item, no lugar dele na lista. */
@Component({
  host: {
    class:
      'grid grid-rows-[1fr] overflow-hidden transition-[grid-template-rows,opacity] duration-300 ease-out motion-reduce:transition-none starting:grid-rows-[0fr] starting:opacity-0',
    '(keydown.escape)': 'escapar()',
    '(transitionend)': 'acompanharAbertura($event)',
  },
  imports: [
    Acao,
    FocoAoSurgir,
    HlmButtonImports,
    HlmInputImports,
    HlmLabelImports,
    HlmTextareaImports,
  ],
  selector: 'app-formulario',
  templateUrl: './formulario.html',
})
export class Formulario<Item, K extends string> {
  private readonly dados = inject(DadosDaBase);
  private readonly elemento = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;
  protected readonly edicao = inject(Edicao);

  protected readonly Icone = Icone;
  protected readonly TipoDeCampo = TipoDeCampo;

  readonly chave = input.required<string>();
  readonly definicao = input.required<Definicao<Item, K>>();
  /** Ausente na criação. */
  readonly item = input<Item>();
  readonly itemId = input<number>();
  /** Ausente no tipo que não pode ser inativado (RN18). */
  readonly ativo = input<boolean>();
  readonly dono = input('');

  private readonly inicial = computed(() => this.definicao().valores(this.item(), this.dono()));
  protected readonly valores = linkedSignal(() => this.inicial());
  protected readonly erro = signal('');
  protected readonly confirmandoRemocao = signal(false);
  protected readonly ocupado = signal(false);
  protected readonly ressalvas = computed(() => {
    const campo = this.definicao().dono;
    const id = this.itemId();
    return campo && id !== undefined
      ? this.dados.conteudo.value().ressalvas.filter((r) => donoDe(r) === dono(campo, id)).length
      : 0;
  });

  constructor() {
    afterNextRender(() => {
      this.elemento.querySelector<HTMLElement>('input, textarea')?.focus({ preventScroll: true });
      this.mostrar();
    });
  }

  protected opcoes(campo: Campo<K>): readonly Opcao[] {
    return campo.opcoes?.(this.dados.conteudo.value()) ?? [];
  }

  protected mudar(chave: K, valor: string): void {
    this.valores.update((valores) => ({ ...valores, [chave]: valor }));
    const inicial = this.inicial();
    const valores = this.valores();
    this.edicao.suja.set(
      this.definicao().campos.some((c) => valores[c.chave] !== inicial[c.chave]),
    );
  }

  protected salvar(): void {
    const { campos, corpo, rota, salvo } = this.definicao();
    const valores = this.valores();
    const mesesInvalidos = campos.filter(
      (campo) => campo.tipo === TipoDeCampo.mes && lerMes(valores[campo.chave]) === null,
    );
    if (mesesInvalidos.length > 0) {
      this.erro.set(
        mesesInvalidos
          .map(({ rotulo }) => `${rotulo} precisa ter mês e ano, como em 03/2026.`)
          .join(' '),
      );
      return;
    }
    this.executar(this.dados.gravar(rota, corpo(valores), this.itemId()), salvo, (id) =>
      id === undefined ? this.chave() : chaveDoItem(rota, id),
    );
  }

  protected cancelar(): void {
    this.edicao.sePuder(() => {
      this.edicao.fechar(this.chave());
    });
  }

  protected escapar(): void {
    if (this.edicao.espera()) {
      this.edicao.continuar();
    } else if (this.confirmandoRemocao()) {
      this.confirmandoRemocao.set(false);
    } else {
      this.cancelar();
    }
  }

  protected alternarAtivo(): void {
    this.edicao.sePuder(() => {
      const { corpo, rota } = this.definicao();
      const ativo = !this.ativo();
      this.valores.set(this.inicial());
      this.executar(
        this.dados.gravar(rota, { ...corpo(this.inicial()), ativo }, this.itemId()),
        ativo ? 'Item reativado.' : 'Item inativado. A análise e o currículo passam a ignorá-lo.',
      );
    });
  }

  protected remover(id: number): void {
    this.confirmandoRemocao.set(false);
    this.executar(this.dados.remover(this.definicao().rota, id), 'Item removido.');
  }

  protected acompanharAbertura(evento: TransitionEvent): void {
    if (evento.target === this.elemento) {
      this.mostrar();
    }
  }

  private mostrar(): void {
    this.elemento.scrollIntoView({ block: 'nearest' });
  }

  private executar<T>(
    pedido: Observable<T>,
    aviso: string,
    focarEm: (resposta: T) => string = () => this.chave(),
  ): void {
    if (this.ocupado()) {
      return;
    }
    this.erro.set('');
    this.ocupado.set(true);
    pedido.subscribe({
      next: (resposta) => {
        toast.success(aviso);
        if (this.edicao.aberta() === this.chave()) {
          this.edicao.fechar(focarEm(resposta));
        }
      },
      error: (falha: unknown) => {
        this.ocupado.set(false);
        this.erro.set(mensagemDe(falha));
      },
    });
  }
}
