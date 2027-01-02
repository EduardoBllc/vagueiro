import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HlmButtonImports } from '@spartan-ng/helm/button';

@Component({
  host: { class: 'block h-full' },
  imports: [HlmButtonImports, RouterLink],
  selector: 'app-inicio',
  templateUrl: './inicio.html',
})
export class Inicio {}
