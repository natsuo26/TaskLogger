import { Component, inject, input } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import { ThemeService } from '../../core/theme.service';

@Component({
  selector: 'app-bar',
  imports: [MatButtonModule, MatIconModule],
  templateUrl: './app-bar.html',
  styleUrl: './app-bar.scss',
})
export class AppBar {
  title = input<string>();

  protected readonly theme = inject(ThemeService);
}
