import { expect } from '@playwright/test';
import { rename } from 'node:fs/promises';
import { test } from './app';

// RF19, RNF01
test('chega à página de status e vê tudo no ar', async ({ page }) => {
  await page.goto('/');

  await page.getByRole('link', { name: 'Ver o status' }).click();

  await expect(page.getByRole('status')).toContainText('Tudo no ar');
});

// RF19, RNF26
test('vê que o banco saiu do ar e que voltou', async ({ app, page }) => {
  const verificar = page.getByRole('button', { name: 'Verificar de novo' });
  const foraDoLugar = `${app.pastaDados}-fora`;
  await page.goto('/status');
  await expect(page.getByRole('status')).toContainText('Tudo no ar');

  await rename(app.pastaDados, foraDoLugar);
  await verificar.click();

  await expect(page.getByRole('status')).toContainText('O banco de dados não está acessível.');

  await rename(foraDoLugar, app.pastaDados);
  await verificar.click();

  await expect(page.getByRole('status')).toContainText('Tudo no ar');
});
