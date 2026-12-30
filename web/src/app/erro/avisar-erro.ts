import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { toast } from '@spartan-ng/brain/sonner';
import { tap } from 'rxjs';
import { components } from '../contrato/contrato.gen';

type Erro = components['schemas']['Erro'];

const SEM_RESPOSTA_DA_API =
  'Não foi possível falar com o vagueiro. Confira se ele está rodando e tente de novo.';

/** Mostra a mensagem de toda requisição que falha; quem chamou ainda recebe o erro. */
export const avisarErro: HttpInterceptorFn = (requisicao, seguir) =>
  seguir(requisicao).pipe(
    tap({
      error: (falha: unknown) => {
        const id = toast.error(mensagemDe(falha), {
          important: true,
          // O botão de fechar do toaster tem o rótulo fixo em inglês (RNF28).
          action: { label: 'Fechar', onClick: () => toast.dismiss(id) },
        });
      },
    }),
  );

function mensagemDe(falha: unknown): string {
  return falha instanceof HttpErrorResponse && ehErroDaApi(falha.error)
    ? falha.error.detail
    : SEM_RESPOSTA_DA_API;
}

function ehErroDaApi(corpo: unknown): corpo is Erro {
  return (
    typeof corpo === 'object' &&
    corpo !== null &&
    'detail' in corpo &&
    typeof corpo.detail === 'string'
  );
}
