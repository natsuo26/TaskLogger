import { Component, computed, input, output } from '@angular/core';
import { MatToolbarModule } from '@angular/material/toolbar';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

@Component({
  selector: 'app-generic-table-toolbar',
  imports: [MatToolbarModule, MatButtonModule, MatIconModule],
  templateUrl: './generic-table-toolbar.html',
  styleUrl: './generic-table-toolbar.scss',
})
export class GenericTableToolbar<T> {
  title = input('');
  selectedRows = input<T[]>([]);

  add = output<void>();
  update = output<T[]>();
  delete = output<T[]>();

  canUpdate = computed(() => this.selectedRows().length === 1);
  canDelete = computed(() => this.selectedRows().length > 0);

  onAdd(): void {
    this.add.emit();
  }

  onUpdate(): void {
    if (this.canUpdate()) {
      this.update.emit(this.selectedRows());
    }
  }

  onDelete(): void {
    if (this.canDelete()) {
      this.delete.emit(this.selectedRows());
    }
  }
}
