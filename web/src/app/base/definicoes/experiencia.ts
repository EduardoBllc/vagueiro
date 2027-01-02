import { Modalidade, TipoDeContrato } from '../../contrato/contrato.gen';
import { Experiencia, Rota } from '../dados-da-base';
import { Dono } from '../dono';
import { lerMes, mesParaDigitar } from '../mes';
import { Definicao, escolhido, opcoesDe, TipoDeCampo } from './definicao';

export const ROTULO_DO_CONTRATO: Record<TipoDeContrato, string> = {
  [TipoDeContrato.clt]: 'CLT',
  [TipoDeContrato.pj]: 'PJ',
  [TipoDeContrato.estagio]: 'Estágio',
  [TipoDeContrato.freelance]: 'Freelance',
  [TipoDeContrato.temporario]: 'Temporário',
  [TipoDeContrato.outro]: 'Outro',
};

export const ROTULO_DA_MODALIDADE: Record<Modalidade, string> = {
  [Modalidade.remoto]: 'Remoto',
  [Modalidade.hibrido]: 'Híbrido',
  [Modalidade.presencial]: 'Presencial',
};

type Chave =
  'cargo' | 'empresa' | 'inicio' | 'fim' | 'contrato' | 'modalidade' | 'local' | 'descricao';

export const EXPERIENCIA: Definicao<Experiencia, Chave> = {
  rota: Rota.experiencias,
  criar: 'Nova experiência',
  editar: 'Editar experiência',
  salvo: 'Experiência salva.',
  dono: Dono.experiencia,
  campos: [
    { chave: 'cargo', rotulo: 'Cargo', tipo: TipoDeCampo.texto, obrigatorio: true },
    { chave: 'empresa', rotulo: 'Empresa', tipo: TipoDeCampo.texto, obrigatorio: true },
    { chave: 'inicio', rotulo: 'Início', tipo: TipoDeCampo.mes, obrigatorio: true },
    { chave: 'fim', rotulo: 'Fim', tipo: TipoDeCampo.mes, dica: 'vazio = atual' },
    {
      chave: 'contrato',
      rotulo: 'Contrato',
      tipo: TipoDeCampo.escolha,
      opcoes: opcoesDe(ROTULO_DO_CONTRATO),
    },
    {
      chave: 'modalidade',
      rotulo: 'Modalidade',
      tipo: TipoDeCampo.escolha,
      opcoes: opcoesDe(ROTULO_DA_MODALIDADE),
    },
    { chave: 'local', rotulo: 'Local', tipo: TipoDeCampo.texto },
    { chave: 'descricao', rotulo: 'Descrição', tipo: TipoDeCampo.textoLongo },
  ],
  valores: (item) => ({
    cargo: item?.cargo ?? '',
    empresa: item?.empresa ?? '',
    inicio: mesParaDigitar(item?.inicio),
    fim: mesParaDigitar(item?.fim),
    contrato: item?.contrato ?? '',
    modalidade: item?.modalidade ?? '',
    local: item?.local ?? '',
    descricao: item?.descricao ?? '',
  }),
  corpo: (valores) => {
    const fim = lerMes(valores.fim);
    const contrato = escolhido(ROTULO_DO_CONTRATO, valores.contrato);
    const modalidade = escolhido(ROTULO_DA_MODALIDADE, valores.modalidade);
    return {
      cargo: valores.cargo,
      empresa: valores.empresa,
      inicio: lerMes(valores.inicio) ?? '',
      local: valores.local,
      descricao: valores.descricao,
      ...(fim && { fim }),
      ...(contrato && { contrato }),
      ...(modalidade && { modalidade }),
    };
  },
};
