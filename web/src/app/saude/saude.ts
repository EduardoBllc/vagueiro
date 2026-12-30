import { HttpClient, HttpContext, HttpStatusCode } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { map, Observable } from 'rxjs';
import { paths, SaudeStatus } from '../contrato/contrato.gen';
import { SEM_AVISO } from '../erro/avisar-erro';

const ROTA = '/api/health' satisfies keyof paths;
type Resposta =
  paths[typeof ROTA]['get']['responses'][HttpStatusCode.Ok]['content']['application/json'];

@Injectable({ providedIn: 'root' })
export class Saude {
  private readonly http = inject(HttpClient);

  consultar(): Observable<SaudeStatus> {
    const context = new HttpContext().set(SEM_AVISO, true);
    return this.http.get<Resposta>(ROTA, { context }).pipe(map(({ status }) => status));
  }
}
