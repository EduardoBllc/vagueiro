/** O campo do contrato que liga uma realização ou ressalva ao item dela. */
export enum Dono {
  perfil = 'sobrePerfil',
  experiencia = 'experienciaId',
  realizacao = 'realizacaoId',
}

interface Ligado {
  sobrePerfil?: boolean;
  experienciaId?: number;
  realizacaoId?: number;
}

export function dono(campo: Dono, id: number | boolean): string {
  return `${campo}:${String(id)}`;
}

const PERFIL: string = Dono.perfil;

/** O dono do item num texto só, para comparar e para o valor da lista de escolha. */
export function donoDe(item: Ligado): string {
  const campo = Object.values(Dono).find((possivel) => item[possivel]);
  return campo ? dono(campo, item[campo] ?? false) : '';
}

/** O caminho de volta: do texto para o campo do contrato. */
export function lerDono(texto: string): Ligado {
  const [campo, id] = texto.split(':');
  if (!campo) {
    return {};
  }
  return campo === PERFIL ? { [PERFIL]: true } : { [campo]: Number(id) };
}
