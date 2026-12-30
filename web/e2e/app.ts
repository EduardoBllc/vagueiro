import { test as base, expect } from '@playwright/test';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { mkdir, open } from 'node:fs/promises';
import { AddressInfo, createServer } from 'node:net';
import { fileURLToPath } from 'node:url';

const EXECUTAVEL = fileURLToPath(new URL('../../api/bin/vagueiro', import.meta.url));

interface App {
  readonly endereco: string;
  readonly pastaDados: string;
}

/** Sobe um executável por teste. Os dados e o log ficam na pasta de resultados do próprio teste. */
export const test = base.extend<{ app: App }>({
  app: async ({ playwright }, use, teste) => {
    const pastaDados = teste.outputPath('dados');
    await mkdir(teste.outputDir, { recursive: true });
    const log = await open(teste.outputPath('vagueiro.log'), 'w');
    const porta = await portaLivre();
    const processo = spawn(EXECUTAVEL, {
      cwd: teste.outputDir,
      // Sem herdar o ambiente, nada leva o teste à pasta de produção (RNF03).
      env: {
        VAGUEIRO_PORTA: String(porta),
        VAGUEIRO_PASTA_DADOS: pastaDados,
        VAGUEIRO_NIVEL_LOG: 'DEBUG',
      },
      stdio: ['ignore', log.fd, log.fd],
    });
    const fim = once(processo, 'exit');
    const endereco = `http://127.0.0.1:${String(porta)}`;

    const cliente = await playwright.request.newContext();
    try {
      const respondeu = expect(async () => {
        await cliente.get(endereco);
      }, 'o executável não respondeu; veja o vagueiro.log do teste').toPass({ timeout: 10_000 });
      const morreu = fim.then(() => {
        throw new Error('o executável saiu ao subir; veja o vagueiro.log do teste');
      });
      await Promise.race([respondeu, morreu]);
      await use({ endereco, pastaDados });
    } finally {
      await cliente.dispose();
      processo.kill();
      await fim;
      await log.close();
    }
  },
  baseURL: async ({ app }, use) => {
    await use(app.endereco);
  },
});

async function portaLivre(): Promise<number> {
  const servidor = createServer().listen(0, '127.0.0.1');
  await once(servidor, 'listening');
  const { port } = servidor.address() as AddressInfo;
  servidor.close();
  await once(servidor, 'close');
  return port;
}
