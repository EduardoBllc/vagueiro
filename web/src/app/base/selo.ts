import { Component } from '@angular/core';

@Component({
  host: {
    class:
      'text-muted-foreground ml-1 inline-block rounded-full border px-2 align-middle text-xs font-normal',
  },
  selector: 'app-selo',
  template: '<ng-content />',
})
export class Selo {}
