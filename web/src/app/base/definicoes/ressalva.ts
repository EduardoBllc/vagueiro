import { Ressalva, Rota } from '../dados-da-base';
import { Dono, dono, donoDe, lerDono } from '../dono';
import { Definicao, TipoDeCampo } from './definicao';
import { experienciasParaEscolher } from './realizacao';

export const RESSALVA: Definicao<Ressalva, 'texto' | 'dono'> = {
  rota: Rota.ressalvas,
  criar: 'Nova ressalva',
  editar: 'Editar ressalva',
  salvo: 'Ressalva salva.',
  campos: [
    {
      chave: 'texto',
      rotulo: 'O que o currículo não pode dizer',
      tipo: TipoDeCampo.textoLongo,
      obrigatorio: true,
    },
    {
      chave: 'dono',
      rotulo: 'Vale para',
      tipo: TipoDeCampo.escolha,
      obrigatorio: true,
      opcoes: (conteudo) => [
        ...(conteudo.perfil ? [{ valor: dono(Dono.perfil, true), rotulo: 'O perfil' }] : []),
        ...experienciasParaEscolher(conteudo),
        ...conteudo.realizacoes.map(({ id, texto }) => ({
          valor: dono(Dono.realizacao, id),
          rotulo: texto,
        })),
      ],
    },
  ],
  valores: (item, donoInicial) => ({
    texto: item?.texto ?? '',
    dono: item ? donoDe(item) : donoInicial,
  }),
  corpo: (valores) => ({ texto: valores.texto, ...lerDono(valores.dono) }),
};
