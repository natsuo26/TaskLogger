import { Component, input } from '@angular/core';
import { AppBar } from '../../features/app-bar/app-bar';

@Component({
  selector: 'app-layout',
  imports: [AppBar],
  templateUrl: './layout.html',
  styleUrl: './layout.scss',
})
export class Layout {
  title = input<string>();
}
