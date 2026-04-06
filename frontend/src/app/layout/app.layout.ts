import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';

@Component({
  selector: 'app-layout',
  standalone: true,
  imports: [RouterOutlet],
  template: `
    <!-- Placeholder: Builder injects Ultima layout here -->
    <div class="min-h-screen">
      <router-outlet />
    </div>
  `,
})
export class AppLayout {}
