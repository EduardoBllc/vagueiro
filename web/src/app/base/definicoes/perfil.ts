import { Perfil, Rota } from '../dados-da-base';
import { Dono } from '../dono';
import { Definicao, TipoDeCampo } from './definicao';

type Chave = keyof Perfil;

export const PERFIL: Definicao<Perfil, Chave> = {
  rota: Rota.perfil,
  criar: 'Preencher perfil',
  editar: 'Editar perfil',
  salvo: 'Perfil salvo.',
  dono: Dono.perfil,
  campos: [
    { chave: 'nome', rotulo: 'Nome', tipo: TipoDeCampo.texto, obrigatorio: true },
    { chave: 'titulo', rotulo: 'Título profissional', tipo: TipoDeCampo.texto },
    { chave: 'email', rotulo: 'E-mail', tipo: TipoDeCampo.texto },
    { chave: 'telefone', rotulo: 'Telefone', tipo: TipoDeCampo.texto },
    { chave: 'local', rotulo: 'Cidade e estado', tipo: TipoDeCampo.texto },
    { chave: 'resumo', rotulo: 'Resumo', tipo: TipoDeCampo.textoLongo },
    { chave: 'links', rotulo: 'Links', tipo: TipoDeCampo.textoLongo, dica: 'um por linha' },
  ],
  valores: (item) => ({
    nome: item?.nome ?? '',
    titulo: item?.titulo ?? '',
    email: item?.email ?? '',
    telefone: item?.telefone ?? '',
    local: item?.local ?? '',
    resumo: item?.resumo ?? '',
    links: item?.links.join('\n') ?? '',
  }),
  corpo: (valores) => ({
    ...valores,
    links: valores.links.split('\n').filter((link) => link.trim() !== ''),
  }),
};
