import { afterNextRender, Directive, ElementRef, inject } from '@angular/core';

/** Leva o foco ao elemento quando ele aparece na tela. */
@Directive({ selector: '[appFocoAoSurgir]' })
export class FocoAoSurgir {
  constructor() {
    const elemento = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;
    afterNextRender(() => {
      elemento.focus();
    });
  }
}
