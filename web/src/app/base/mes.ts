const MES_DIGITADO = /^(0?[1-9]|1[0-2])\/(\d{4})$/;
const DIGITOS_DO_MES = 2;
const nomeDoMes = new Intl.DateTimeFormat('pt-BR', { month: 'short' });

/** De 2026-03 para 03/2026. */
export function mesParaDigitar(mes = ''): string {
  return mes.split('-').reverse().join('/');
}

/** De 03/2026 para 2026-03, ou null se não for um mês. Vazio continua vazio. */
export function lerMes(digitado: string): string | null {
  const limpo = digitado.trim();
  const [, mes, ano] = MES_DIGITADO.exec(limpo) ?? [];
  if (mes && ano) {
    return `${ano}-${mes.padStart(DIGITOS_DO_MES, '0')}`;
  }
  return limpo === '' ? '' : null;
}

/** De 2026-03 para mar/2026. */
export function mesPorExtenso(mes: string): string {
  const [ano, numero] = mes.split('-');
  const nome = nomeDoMes.format(new Date(Number(ano), Number(numero) - 1));
  return `${nome.replace('.', '')}/${String(ano)}`;
}
