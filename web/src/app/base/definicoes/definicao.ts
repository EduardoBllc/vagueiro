import { Conteudo, Corpo, Rota } from '../dados-da-base';
import { Dono } from '../dono';

export enum TipoDeCampo {
  texto,
  textoLongo,
  mes,
  escolha,
}

export interface Opcao {
  readonly valor: string;
  readonly rotulo: string;
}

export interface Campo<K extends string> {
  readonly chave: K;
  readonly rotulo: string;
  readonly tipo: TipoDeCampo;
  readonly obrigatorio?: boolean;
  /** No lugar de "opcional". */
  readonly dica?: string;
  readonly opcoes?: (conteudo: Conteudo) => readonly Opcao[];
}

export type Valores<K extends string> = Readonly<Record<K, string>>;

/** O que o formulário precisa saber de um tipo de item. */
export interface Definicao<Item, K extends string> {
  readonly rota: Rota;
  readonly criar: string;
  readonly editar: string;
  readonly salvo: string;
  /** Como as ressalvas se ligam a este tipo. */
  readonly dono?: Dono;
  readonly campos: readonly Campo<K>[];
  readonly valores: (item: Item | undefined, dono: string) => Valores<K>;
  readonly corpo: (valores: Valores<K>) => Corpo;
}

/** O valor escolhido, ou undefined se nenhum foi. */
export function escolhido<T extends string>(
  rotulos: Readonly<Record<T, string>>,
  valor: string,
): T | undefined {
  return (Object.keys(rotulos) as T[]).find((possivel) => possivel === valor);
}

export function opcoesDe(rotulos: Readonly<Record<string, string>>): () => readonly Opcao[] {
  const opcoes = Object.entries(rotulos).map(([valor, rotulo]) => ({ valor, rotulo }));
  return () => opcoes;
}
