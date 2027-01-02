import { CanDeactivateFn, Routes } from '@angular/router';
import type { Experiencias } from './base/experiencias/experiencias';
import type { Perfil } from './base/perfil/perfil';
import { Inicio } from './inicio/inicio';
import { Status } from './status/status';

const perguntarAntesDeSair: CanDeactivateFn<Experiencias | Perfil> = (pagina) =>
  pagina.edicao.podeSair();

export const routes: Routes = [
  { path: '', component: Inicio, title: 'vagueiro' },
  {
    path: 'base',
    loadComponent: async () => (await import('./base/base')).Base,
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'experiencias' },
      {
        path: 'perfil',
        loadComponent: async () => (await import('./base/perfil/perfil')).Perfil,
        title: 'Perfil na base do vagueiro',
        canDeactivate: [perguntarAntesDeSair],
      },
      {
        path: 'experiencias',
        loadComponent: async () => (await import('./base/experiencias/experiencias')).Experiencias,
        title: 'Experiências na base do vagueiro',
        canDeactivate: [perguntarAntesDeSair],
      },
    ],
  },
  { path: 'status', component: Status, title: 'Status do vagueiro' },
];
