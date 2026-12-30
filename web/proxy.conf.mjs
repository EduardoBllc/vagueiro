import { existsSync, readFileSync } from 'node:fs';
import { env } from 'node:process';
import { parseEnv } from 'node:util';

// Mesma precedência da api: o ambiente vence o arquivo, que é opcional.
const caminho = new URL('../api/.env', import.meta.url);
const arquivo = existsSync(caminho) ? parseEnv(readFileSync(caminho, 'utf8')) : {};
const porta = env.VAGUEIRO_PORTA ?? arquivo.VAGUEIRO_PORTA;
if (!porta) {
  throw new Error(
    'Informe VAGUEIRO_PORTA em api/.env ou no ambiente; `just preparar` cria o arquivo.',
  );
}

export default { '/api': { target: `http://127.0.0.1:${porta}` } };
