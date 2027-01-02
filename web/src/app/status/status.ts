import { Component, computed, inject } from '@angular/core';
import { rxResource } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { HlmButtonImports } from '@spartan-ng/helm/button';
import { mensagemDe } from '../erro/avisar-erro';
import { Saude } from '../saude/saude';

@Component({
  host: { class: 'block h-full' },
  imports: [HlmButtonImports, RouterLink],
  selector: 'app-status',
  templateUrl: './status.html',
})
export class Status {
  private readonly saude = inject(Saude);

  protected readonly consulta = rxResource({ stream: () => this.saude.consultar() });
  protected readonly falha = computed(() => {
    const erro = this.consulta.error();
    return erro && mensagemDe(erro);
  });
}
