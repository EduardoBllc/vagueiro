import { HttpStatusCode, provideHttpClient, withInterceptors } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
  TestRequest,
} from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { App } from '../app';
import { routes } from '../app.routes';
import { components, ErroType, SaudeStatus } from '../contrato/contrato.gen';
import { avisarErro } from '../erro/avisar-erro';

const ROTA = '/api/health';
const BANCO_FORA_DO_AR: components['schemas']['Erro'] = {
  type: ErroType.about_blank,
  title: 'Service Unavailable',
  status: HttpStatusCode.ServiceUnavailable,
  detail: 'O banco de dados não está acessível.',
};

describe('página de status', () => {
  let api: HttpTestingController;
  let pagina: HTMLElement;
  let consulta: TestRequest;

  beforeEach(async () => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([avisarErro])),
        provideHttpClientTesting(),
        provideRouter(routes),
      ],
    });
    api = TestBed.inject(HttpTestingController);
    pagina = TestBed.createComponent(App).nativeElement as HTMLElement;
    await TestBed.inject(Router).navigateByUrl('/status');
    await vi.waitFor(() => {
      consulta = api.expectOne(ROTA);
    });
  });

  // RF19
  it('mostra tudo no ar quando a api responde bem', async () => {
    consulta.flush({ status: SaudeStatus.ok });

    await vi.waitFor(() => {
      expect(pagina.textContent).toContain('Tudo no ar');
    });
  });

  // RF19, RNF26
  it('diz o que falhou, sem repetir num aviso, e volta ao normal ao verificar de novo', async () => {
    consulta.flush(BANCO_FORA_DO_AR, {
      status: BANCO_FORA_DO_AR.status,
      statusText: BANCO_FORA_DO_AR.title,
    });

    await vi.waitFor(() => {
      expect(pagina.textContent).toContain(BANCO_FORA_DO_AR.detail);
    });
    expect(pagina.querySelector('[data-sonner-toast]')).toBeNull();

    pagina.querySelector('button')?.click();
    await vi.waitFor(() => {
      api.expectOne(ROTA).flush({ status: SaudeStatus.ok });
    });

    await vi.waitFor(() => {
      expect(pagina.textContent).toContain('Tudo no ar');
    });
    expect(pagina.textContent).not.toContain('Fora do ar');
  });
});
