import { TestBed } from '@angular/core/testing';
import { App } from './app';

describe('App', () => {
  // RNF28
  it('dá nome em português à região de avisos', async () => {
    const tela = TestBed.createComponent(App);

    await tela.whenStable();

    const regiao = (tela.nativeElement as HTMLElement).querySelector('[aria-live]');
    expect(regiao?.getAttribute('aria-label')).toBe('Avisos alt+T');
  });
});
