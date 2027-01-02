import {
  HttpClient,
  HttpStatusCode,
  provideHttpClient,
  withInterceptors,
} from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { App } from '../app';
import { components, ErroType } from '../contrato/contrato.gen';
import { avisarErro } from './avisar-erro';

const ROTA = '/api/health';

describe('aviso de erro', () => {
  let tela: ComponentFixture<App>;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([avisarErro])),
        provideHttpClientTesting(),
        provideRouter([]),
      ],
    });
    tela = TestBed.createComponent(App);
  });

  function falhar(responder: (api: HttpTestingController) => void) {
    const erroRecebido = vi.fn();
    TestBed.inject(HttpClient).get(ROTA).subscribe({ error: erroRecebido });
    responder(TestBed.inject(HttpTestingController));
    expect(erroRecebido).toHaveBeenCalledOnce();
  }

  // RNF26
  it('mostra a mensagem que a api respondeu', async () => {
    const erro: components['schemas']['Erro'] = {
      type: ErroType.about_blank,
      title: 'Internal Server Error',
      status: HttpStatusCode.InternalServerError,
      detail: 'Mensagem da api.',
    };

    falhar((api) => {
      api.expectOne(ROTA).flush(erro, { status: erro.status, statusText: erro.title });
    });

    await vi.waitFor(() => {
      expect(textoDe(tela)).toContain(erro.detail);
    });
  });

  // RNF26
  it('avisa quando a api não responde', async () => {
    falhar((api) => {
      api.expectOne(ROTA).error(new ProgressEvent('error'));
    });

    await vi.waitFor(() => {
      expect(textoDe(tela)).toContain('Não foi possível falar com o vagueiro.');
    });
  });
});

function textoDe(tela: ComponentFixture<App>): string {
  return (tela.nativeElement as HTMLElement).textContent;
}
