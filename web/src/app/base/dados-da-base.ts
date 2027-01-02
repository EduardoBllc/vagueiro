import { HttpClient, HttpContext, HttpErrorResponse, HttpStatusCode } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { rxResource } from '@angular/core/rxjs-interop';
import { catchError, forkJoin, map, Observable, of, switchMap, tap, throwError } from 'rxjs';
import { components } from '../contrato/contrato.gen';
import { SEM_AVISO } from '../erro/avisar-erro';

type Esquemas = components['schemas'];
export type Perfil = Esquemas['Perfil'];
/** O contrato exige o ativo na leitura, mas o gerador de tipos o deixa opcional. */
type Lido<T extends { ativo?: boolean }> = T & Required<Pick<T, 'ativo'>>;
export type Experiencia = Lido<Esquemas['Experiencia']>;
export type Realizacao = Lido<Esquemas['Realizacao']>;
export type Ressalva = Esquemas['Ressalva'];

export type Corpo =
  | Perfil
  | Esquemas['DadosDaExperiencia']
  | Esquemas['DadosDaRealizacao']
  | Esquemas['DadosDaRessalva'];

export enum Rota {
  perfil = '/api/perfil',
  experiencias = '/api/experiencias',
  realizacoes = '/api/realizacoes',
  ressalvas = '/api/ressalvas',
}

export interface Conteudo {
  readonly perfil: Perfil | null;
  readonly experiencias: readonly Experiencia[];
  readonly realizacoes: readonly Realizacao[];
  readonly ressalvas: readonly Ressalva[];
}

const NAO_ENCONTRADO: number = HttpStatusCode.NotFound;
const VAZIO: Conteudo = { perfil: null, experiencias: [], realizacoes: [], ressalvas: [] };
const context = new HttpContext().set(SEM_AVISO, true);

/** A base lida da api. Depois de cada mudança, relê tudo: uma remoção leva junto as ressalvas. */
@Injectable()
export class DadosDaBase {
  private readonly http = inject(HttpClient);

  readonly conteudo = rxResource({ stream: () => this.ler(), defaultValue: VAZIO });

  /** Devolve o id do item, que só o perfil não tem. */
  gravar(rota: Rota, corpo: Corpo, id?: number): Observable<number | undefined> {
    const cria = id === undefined && rota !== Rota.perfil;
    return this.http
      .request<{ id?: number }>(cria ? 'POST' : 'PUT', endereco(rota, id), { body: corpo, context })
      .pipe(switchMap((gravado) => this.reler().pipe(map(() => gravado.id))));
  }

  remover(rota: Rota, id: number): Observable<unknown> {
    return this.http.delete(endereco(rota, id), { context }).pipe(switchMap(() => this.reler()));
  }

  /** A mudança já foi gravada: se a releitura falha, quem mostra é a página, não o formulário. */
  private reler(): Observable<unknown> {
    return this.ler().pipe(
      tap((conteudo) => {
        this.conteudo.set(conteudo);
      }),
      catchError(() => of(this.conteudo.reload())),
    );
  }

  private ler(): Observable<Conteudo> {
    return forkJoin({
      perfil: this.lerPerfil(),
      experiencias: this.http.get<Experiencia[]>(Rota.experiencias, { context }),
      realizacoes: this.http.get<Realizacao[]>(Rota.realizacoes, { context }),
      ressalvas: this.http.get<Ressalva[]>(Rota.ressalvas, { context }),
    });
  }

  private lerPerfil(): Observable<Perfil | null> {
    return this.http
      .get<Perfil>(Rota.perfil, { context })
      .pipe(
        catchError((falha: unknown) =>
          falha instanceof HttpErrorResponse && falha.status === NAO_ENCONTRADO
            ? of(null)
            : throwError(() => falha),
        ),
      );
  }
}

function endereco(rota: Rota, id?: number): string {
  return id === undefined ? rota : `${rota}/${String(id)}`;
}
