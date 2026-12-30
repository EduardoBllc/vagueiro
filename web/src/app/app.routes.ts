import { Routes } from '@angular/router';
import { Inicio } from './inicio/inicio';
import { Status } from './status/status';

export const routes: Routes = [
  { path: '', component: Inicio, title: 'vagueiro' },
  { path: 'status', component: Status, title: 'Status do vagueiro' },
];
