import { Conteudo, Realizacao, Rota } from '../dados-da-base';
import { Dono, dono, donoDe, lerDono } from '../dono';
import { Definicao, Opcao, TipoDeCampo } from './definicao';

export const REALIZACAO: Definicao<Realizacao, 'texto' | 'dono'> = {
  rota: Rota.realizacoes,
  criar: 'Nova realização',
  editar: 'Editar realização',
  salvo: 'Realização salva.',
  dono: Dono.realizacao,
  campos: [
    { chave: 'texto', rotulo: 'O que você fez', tipo: TipoDeCampo.textoLongo, obrigatorio: true },
    {
      chave: 'dono',
      rotulo: 'Ligada a',
      tipo: TipoDeCampo.escolha,
      obrigatorio: true,
      opcoes: experienciasParaEscolher,
    },
  ],
  valores: (item, donoInicial) => ({
    texto: item?.texto ?? '',
    dono: item ? donoDe(item) : donoInicial,
  }),
  corpo: (valores) => ({ texto: valores.texto, ...lerDono(valores.dono) }),
};

export function experienciasParaEscolher({ experiencias }: Conteudo): readonly Opcao[] {
  return experiencias.map(({ id, cargo, empresa }) => ({
    valor: dono(Dono.experiencia, id),
    rotulo: `${cargo}, ${empresa}`,
  }));
}
