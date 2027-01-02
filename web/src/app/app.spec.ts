import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { App } from './app';

describe('App', () => {
  // RNF28
  it('dá nome em português à região de avisos', async () => {
    TestBed.configureTestingModule({ providers: [provideRouter([])] });
    const tela = TestBed.createComponent(App);

    await tela.whenStable();

    const regiao = (tela.nativeElement as HTMLElement).querySelector('[aria-live]');
    expect(regiao?.getAttribute('aria-label')).toBe('Avisos alt+T');
  });
});
