import { HttpClient, HttpStatusCode } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { map, Observable } from 'rxjs';
import { paths, SaudeStatus } from '../contrato/contrato.gen';

const ROTA = '/api/health' satisfies keyof paths;
type Resposta =
  paths[typeof ROTA]['get']['responses'][HttpStatusCode.Ok]['content']['application/json'];

@Injectable({ providedIn: 'root' })
export class Saude {
  private readonly http = inject(HttpClient);

  consultar(): Observable<SaudeStatus> {
    return this.http.get<Resposta>(ROTA).pipe(map(({ status }) => status));
  }
}
