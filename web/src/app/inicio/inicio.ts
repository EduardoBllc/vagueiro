import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HlmButtonImports } from '@spartan-ng/helm/button';

@Component({
  imports: [HlmButtonImports, RouterLink],
  selector: 'app-inicio',
  templateUrl: './inicio.html',
})
export class Inicio {}
