import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { HlmToasterImports } from '@spartan-ng/helm/sonner';

@Component({
  imports: [HlmToasterImports, RouterOutlet],
  selector: 'app-root',
  template: `
    <router-outlet />
    <hlm-toaster />
  `,
})
export class App {}
