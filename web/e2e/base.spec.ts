import { expect, Locator, Page } from '@playwright/test';
import { test } from './app';

const TELA = { width: 1280, height: 600 };
const TELA_DE_CELULAR = { width: 390, height: 700 };
const ALEM_DO_FIM = 9999;
const EXPERIENCIAS = ['Atendente', 'Estagiária', 'Júnior', 'Plena', 'Sênior', 'Líder'];

function botao(onde: Page | Locator, name: string): Locator {
  return onde.getByRole('button', { name, exact: true });
}

async function criarExperiencia(page: Page, cargo: string, inicio: string): Promise<void> {
  await botao(page, 'Nova experiência').click();
  await page.getByLabel('Cargo').fill(cargo);
  await page.getByLabel('Empresa').fill('Loja Exemplo');
  await page.getByLabel('Início').fill(inicio);
  await botao(page, 'Salvar').click();
  await expect(botao(page, `Editar experiência: ${cargo}`)).toBeFocused();
}

// RF02, RN18, RN19, RNF31
test('preenche o perfil e cuida de uma experiência do começo ao fim', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('link', { name: 'Base' }).click();
  await page.getByRole('link', { name: 'Perfil' }).click();
  await botao(page, 'Preencher perfil').click();
  await page.getByLabel('Nome').fill('Ana Souza');
  await botao(page, 'Salvar').click();
  await expect(page.getByRole('definition').filter({ hasText: 'Ana Souza' })).toBeVisible();

  await page.getByRole('link', { name: 'Experiências' }).click();
  await criarExperiencia(page, 'Atendente', '02/2018');
  const cartao = page.getByRole('article');
  await botao(cartao, '+ Ressalva').click();
  await cartao.getByLabel('O que o currículo não pode dizer').fill('Não liderou a equipe');
  await botao(cartao, 'Salvar').click();
  await expect(cartao).toContainText('Ressalva: Não liderou a equipe');

  const editar = botao(page, 'Editar experiência: Atendente');
  for (const [fim, periodo] of [
    ['11/2020', 'fev/2018 a nov/2020'],
    ['', 'fev/2018 até hoje'],
  ] as const) {
    await editar.click();
    await cartao.getByLabel('Fim').fill(fim);
    await botao(cartao, 'Salvar').click();
    await expect(cartao).toContainText(periodo);
  }

  await editar.hover();
  await expect(page.getByRole('tooltip')).toHaveText('Editar');
  await editar.click();
  await botao(cartao, 'Inativar').click();
  await expect(cartao).toContainText('Inativa');

  await editar.click();
  await botao(cartao, 'Remover').click();
  await expect(cartao).toContainText('A ressalva deste item sai junto.');
  await botao(cartao, 'Remover de vez').click();
  await expect(page.getByText('Nada cadastrado em experiências.')).toBeVisible();
});

// RF02, RNF28
test('cria e edita só com o teclado', async ({ page }) => {
  await page.goto('/base/experiencias');

  await botao(page, 'Nova experiência').focus();
  await page.keyboard.press('Enter');
  await expect(page.getByLabel('Cargo')).toBeFocused();
  await page.keyboard.type('Atendente');
  await page.keyboard.press('Tab');
  await page.keyboard.type('Café Modelo');
  await page.keyboard.press('Tab');
  await page.keyboard.type('02/2018');
  await page.keyboard.press('Enter');
  const editar = botao(page, 'Editar experiência: Atendente');
  await expect(editar).toBeFocused();

  await page.keyboard.press('Enter');
  await expect(page.getByLabel('Cargo')).toBeFocused();
  await page.keyboard.press('Escape');

  await expect(editar).toBeFocused();
});

// RNF30
test('rola só o conteúdo, com topo e menu sempre à vista', async ({ page }) => {
  // Sem animação: a rolagem que acompanha a abertura disputaria com a do teste.
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.setViewportSize(TELA);
  await page.goto('/base/experiencias');
  for (const [indice, cargo] of EXPERIENCIAS.entries()) {
    await criarExperiencia(page, cargo, `02/201${String(indice)}`);
  }

  for (const tela of [TELA, TELA_DE_CELULAR]) {
    await page.setViewportSize(tela);
    await botao(page, 'Editar experiência: Atendente').click();
    await page.getByLabel('Cargo').hover();
    await page.mouse.wheel(0, ALEM_DO_FIM);

    await expect(botao(page, '+ Ressalva').last()).toBeInViewport();
    await expect(page.getByRole('link', { name: 'vagueiro' })).toBeInViewport();
    await expect(page.getByRole('link', { name: 'Perfil' })).toBeInViewport();
    const rolagem = await page.evaluate((longe) => {
      const pagina = document.documentElement;
      scrollTo(longe, longe);
      return {
        y: scrollY,
        x: scrollX,
        sobraY: pagina.scrollHeight - innerHeight,
        sobraX: pagina.scrollWidth - innerWidth,
      };
    }, ALEM_DO_FIM);
    expect(rolagem).toEqual({ y: 0, x: 0, sobraY: 0, sobraX: 0 });
    await botao(page, 'Cancelar').click();
  }
});
