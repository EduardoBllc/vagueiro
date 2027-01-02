import {
  HttpErrorResponse,
  HttpRequest,
  HttpResponse,
  HttpStatusCode,
  provideHttpClient,
  withInterceptors,
} from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { Observable, of, throwError } from 'rxjs';
import { App } from '../app';
import { routes } from '../app.routes';
import { ErroType, TipoDeContrato } from '../contrato/contrato.gen';
import { avisarErro } from '../erro/avisar-erro';
import { Experiencia, Perfil, Realizacao, Ressalva, Rota } from './dados-da-base';

const PERFIL_NA_API: string = Rota.perfil;
const ID_NOVO = 90;
const CARGO = 'Cargo';
const ATUAL: Experiencia = {
  id: 1,
  ativo: true,
  cargo: 'Desenvolvedora backend',
  empresa: 'Loja Exemplo',
  inicio: '2024-01',
  contrato: TipoDeContrato.clt,
};
const ANTIGA: Experiencia = {
  id: 2,
  ativo: false,
  cargo: 'Atendente',
  empresa: 'Café Modelo',
  inicio: '2018-02',
  fim: '2020-11',
};
const FEITA: Realizacao = { id: 3, ativo: true, texto: 'Migrou os relatórios', experienciaId: 1 };
const DA_EXPERIENCIA: Ressalva = {
  id: 4,
  texto: 'Não liderou a equipe',
  sobrePerfil: false,
  experienciaId: 1,
};
const PERFIL: Perfil = { nome: 'Ana Souza', links: ['https://exemplo.com/ana'] };

interface Pedido {
  readonly metodo: string;
  readonly url: string;
  readonly corpo: unknown;
}

/** Responde às leituras com o conteúdo do teste e guarda as gravações. */
class Api {
  perfil: Perfil | null = PERFIL;
  listas: Record<string, unknown[]> = {
    [Rota.experiencias]: [ATUAL, ANTIGA],
    [Rota.realizacoes]: [FEITA],
    [Rota.ressalvas]: [DA_EXPERIENCIA],
  };
  recusa: { status: HttpStatusCode; detail: string } | null = null;
  foraDoAr = false;
  readonly gravados: Pedido[] = [];

  responder({ method, url, body }: HttpRequest<unknown>): Observable<HttpResponse<unknown>> {
    if (this.foraDoAr) {
      return throwError(() => new HttpErrorResponse({ status: 0 }));
    }
    if (method === 'GET') {
      return url === PERFIL_NA_API && !this.perfil
        ? falhar(HttpStatusCode.NotFound, 'O perfil ainda não foi preenchido.')
        : of(new HttpResponse({ body: this.listas[url] ?? this.perfil }));
    }
    this.gravados.push({ metodo: method, url, corpo: body });
    return this.recusa
      ? falhar(this.recusa.status, this.recusa.detail)
      : of(new HttpResponse({ body: { id: ID_NOVO } }));
  }
}

function falhar(status: HttpStatusCode, detail: string): Observable<never> {
  const error = { type: ErroType.about_blank, title: '', status, detail };
  return throwError(() => new HttpErrorResponse({ status, error }));
}

describe('página da base', () => {
  let api: Api;
  let pagina: HTMLElement;

  beforeEach(() => {
    // O jsdom não implementa a rolagem.
    Element.prototype.scrollIntoView = vi.fn();
    api = new Api();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(
          withInterceptors([avisarErro, (pedido: HttpRequest<unknown>) => api.responder(pedido)]),
        ),
        provideRouter(routes),
      ],
    });
  });

  afterEach(() => {
    pagina.remove();
  });

  async function abrir(url: string): Promise<void> {
    pagina = TestBed.createComponent(App).nativeElement as HTMLElement;
    document.body.append(pagina);
    await TestBed.inject(Router).navigateByUrl(url);
    await vi.waitFor(() => {
      expect(pagina.querySelector('h1, [role=alert]')).not.toBeNull();
    });
  }

  function botao(nome: string): HTMLButtonElement | undefined {
    return [...pagina.querySelectorAll('button')].find(
      (b) => (b.getAttribute('aria-label') ?? b.textContent.trim()) === nome,
    );
  }

  async function clicar(nome: string): Promise<void> {
    await vi.waitFor(() => {
      expect(botao(nome), `botão "${nome}"`).toBeDefined();
    });
    botao(nome)?.click();
  }

  function campo(rotulo: string): HTMLInputElement {
    const label = [...pagina.querySelectorAll('label')].find((l) =>
      l.textContent.trim().startsWith(rotulo),
    );
    const controle = label && pagina.querySelector<HTMLInputElement>(`#${label.htmlFor}`);
    if (!controle) {
      throw new Error(`não há campo "${rotulo}"`);
    }
    return controle;
  }

  async function preencher(rotulo: string, valor: string): Promise<void> {
    await vi.waitFor(() => campo(rotulo));
    const controle = campo(rotulo);
    controle.value = valor;
    controle.dispatchEvent(new Event(controle.tagName === 'SELECT' ? 'change' : 'input'));
  }

  async function esperarTexto(texto: string): Promise<void> {
    await vi.waitFor(() => {
      expect(pagina.textContent).toContain(texto);
    });
  }

  // RF02, RN18
  it('mostra as experiências com o que pertence a cada uma e distingue as inativas', async () => {
    await abrir('/base');

    const [atual, antiga] = [...pagina.querySelectorAll('article')].map((a) => a.textContent);
    expect(atual).toContain('Loja Exemplo · jan/2024 até hoje · CLT');
    expect(atual).toContain('Migrou os relatórios');
    expect(atual).toContain('Não liderou a equipe');
    expect(atual).not.toContain('Inativa');
    expect(antiga).toContain('fev/2018 a nov/2020');
    expect(antiga).toContain('Inativa');
    expect(pagina.querySelector('nav[aria-label="Tipos de item"]')?.textContent).toContain(
      '1 inativa',
    );
  });

  // RF02
  it('cria uma experiência com os meses no formato da api', async () => {
    await abrir('/base/experiencias');

    await clicar('Nova experiência');
    await preencher(CARGO, 'Analista');
    await preencher('Empresa', 'Banco Modelo');
    await preencher('Início', '3/2021');
    await preencher('Contrato', TipoDeContrato.pj);
    await clicar('Salvar');

    await vi.waitFor(() => {
      expect(api.gravados).toEqual([
        {
          metodo: 'POST',
          url: Rota.experiencias,
          corpo: {
            cargo: 'Analista',
            empresa: 'Banco Modelo',
            inicio: '2021-03',
            local: '',
            descricao: '',
            contrato: TipoDeContrato.pj,
          },
        },
      ]);
    });
  });

  // RF02
  it('edita no lugar do item, sem tirar os outros da lista, e devolve o foco a ele', async () => {
    await abrir('/base/experiencias');

    await clicar('Editar experiência: Desenvolvedora backend');
    await preencher(CARGO, 'Desenvolvedora sênior');
    expect(pagina.textContent).toContain(ANTIGA.cargo);
    expect(pagina.querySelector('article')?.querySelector('form')).not.toBeNull();
    api.listas[Rota.experiencias] = [{ ...ATUAL, id: ID_NOVO }, ANTIGA];
    await clicar('Salvar');

    await vi.waitFor(() => {
      expect(document.activeElement).toBe(botao('Editar experiência: Desenvolvedora backend'));
    });
    expect(api.gravados[0]).toMatchObject({
      metodo: 'PUT',
      url: `${Rota.experiencias}/1`,
      corpo: { cargo: 'Desenvolvedora sênior', inicio: '2024-01' },
    });
  });

  // RNF26
  it('mostra a mensagem da api no formulário e mantém o que foi digitado', async () => {
    const detail = 'O fim não pode ser antes do início.';
    api.recusa = { status: HttpStatusCode.BadRequest, detail };
    await abrir('/base/experiencias');

    await clicar('Editar experiência: Desenvolvedora backend');
    await preencher('Fim', '12/2023');
    await clicar('Salvar');

    await esperarTexto(detail);
    expect(campo('Fim').value).toBe('12/2023');
    expect(pagina.querySelector('[data-sonner-toast]')).toBeNull();
  });

  it('pede o mês no formato da tela antes de enviar', async () => {
    await abrir('/base/experiencias');

    await clicar('Editar experiência: Desenvolvedora backend');
    await preencher('Início', '13/2024');
    await clicar('Salvar');

    await esperarTexto('Início precisa ter mês e ano, como em 03/2026.');
    expect(api.gravados).toEqual([]);
  });

  // RF02, RN18
  it.each([
    { nome: 'inativa a ativa', cargo: ATUAL.cargo, acao: 'Inativar', id: ATUAL.id, ativo: false },
    {
      nome: 'reativa a inativa',
      cargo: ANTIGA.cargo,
      acao: 'Reativar',
      id: ANTIGA.id,
      ativo: true,
    },
  ])('$nome', async ({ cargo, acao, id, ativo }) => {
    await abrir('/base/experiencias');

    await clicar(`Editar experiência: ${cargo}`);
    await clicar(acao);

    await vi.waitFor(() => {
      expect(api.gravados[0]).toMatchObject({
        metodo: 'PUT',
        url: `${Rota.experiencias}/${String(id)}`,
        corpo: { cargo, ativo },
      });
    });
  });

  // RF02, RN19
  it('confirma a remoção, avisa das ressalvas e mostra a recusa da api', async () => {
    const detail = 'Há projetos ou realizações ligados a este item.';
    api.recusa = { status: HttpStatusCode.Conflict, detail };
    await abrir('/base/experiencias');

    await clicar('Editar experiência: Desenvolvedora backend');
    await clicar('Remover');
    await esperarTexto('A ressalva deste item sai junto.');
    expect(api.gravados).toEqual([]);
    await clicar('Remover de vez');

    await esperarTexto(detail);
    expect(api.gravados[0]).toMatchObject({
      metodo: 'DELETE',
      url: `${Rota.experiencias}/1`,
    });
  });

  // RF02
  it.each([
    {
      nome: 'realização',
      abre: '+ Realização',
      rotulo: 'O que você fez',
      url: Rota.realizacoes,
      corpo: { texto: 'Um texto', experienciaId: 1 },
    },
    {
      nome: 'ressalva',
      abre: '+ Ressalva',
      rotulo: 'O que o currículo não pode dizer',
      url: Rota.ressalvas,
      corpo: { texto: 'Um texto', experienciaId: 1 },
    },
  ])('cria $nome ligada à experiência em que foi pedida', async ({ abre, rotulo, url, corpo }) => {
    await abrir('/base/experiencias');

    await clicar(abre);
    await preencher(rotulo, 'Um texto');
    await clicar('Salvar');

    await vi.waitFor(() => {
      expect(api.gravados).toEqual([{ metodo: 'POST', url, corpo }]);
    });
  });

  // RN18
  it('não oferece inativar uma ressalva', async () => {
    await abrir('/base/experiencias');

    await clicar('Editar ressalva: Não liderou a equipe');

    await vi.waitFor(() => {
      expect(botao('Remover')).toBeDefined();
    });
    expect(botao('Inativar')).toBeUndefined();
  });

  it('pergunta antes de trocar de formulário com mudanças não salvas', async () => {
    await abrir('/base/experiencias');
    await clicar('Editar experiência: Desenvolvedora backend');
    await preencher(CARGO, 'Mudado');

    await clicar('Editar experiência: Atendente');
    await esperarTexto('Há mudanças não salvas.');
    await clicar('Continuar editando');
    await vi.waitFor(() => {
      expect(botao('Salvar')).toBeDefined();
    });
    expect(campo(CARGO).value).toBe('Mudado');

    await clicar('Editar experiência: Atendente');
    await clicar('Descartar');

    await vi.waitFor(() => {
      expect(campo(CARGO).value).toBe('Atendente');
    });
  });

  it('pergunta antes de sair da página com mudanças não salvas', async () => {
    await abrir('/base/experiencias');
    const router = TestBed.inject(Router);
    await clicar('Editar experiência: Desenvolvedora backend');
    await preencher(CARGO, 'Mudado');

    const ficou = router.navigateByUrl('/status');
    await clicar('Continuar editando');
    expect(await ficou).toBe(false);
    expect(campo(CARGO).value).toBe('Mudado');

    const saiu = router.navigateByUrl('/status');
    await clicar('Descartar');
    expect(await saiu).toBe(true);
  });

  // RF02
  it('convida a preencher o perfil vazio e grava um link por linha', async () => {
    api.perfil = null;
    await abrir('/base/perfil');
    await esperarTexto('O perfil ainda não foi preenchido.');

    await clicar('Preencher perfil');
    await preencher('Nome', 'Ana Souza');
    await preencher('Links', 'https://exemplo.com/a\n\nhttps://exemplo.com/b\n');
    await clicar('Salvar');

    await vi.waitFor(() => {
      expect(api.gravados[0]).toMatchObject({
        metodo: 'PUT',
        url: Rota.perfil,
        corpo: { nome: 'Ana Souza', links: ['https://exemplo.com/a', 'https://exemplo.com/b'] },
      });
    });
  });

  // RNF26
  it('diz que a base não pôde ser lida e lê de novo quando a pessoa pede', async () => {
    api.foraDoAr = true;
    await abrir('/base/experiencias');
    await esperarTexto('Não foi possível falar com o vagueiro.');

    api.foraDoAr = false;
    await clicar('Tentar de novo');

    await esperarTexto('Desenvolvedora backend');
  });
});
