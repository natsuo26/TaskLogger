import { Component, TemplateRef, computed, input, output, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatTableModule } from '@angular/material/table';
import { MatCheckboxModule } from '@angular/material/checkbox';
import { ScrollingModule } from '@angular/cdk/scrolling';
import { MatSortModule, Sort } from '@angular/material/sort';

export interface GenericTableCellContext<T> {
  $implicit: T;
  row: T;
  column: ColumnDef<T>;
}

export interface ColumnDef<T> {
  key: keyof T & string;
  header: string;
  formatter?: (value: T[keyof T], row: T) => string;
  cellTemplate?: TemplateRef<GenericTableCellContext<T>>;
}

@Component({
  selector: 'app-generic-table',
  imports: [CommonModule, MatTableModule, MatCheckboxModule, ScrollingModule, MatSortModule],
  templateUrl: './generic-table.html',
  styleUrl: './generic-table.scss',
})
export class GenericTable<T> {
  data = input.required<T[]>();
  columns = input.required<ColumnDef<T>[]>();
  rowId = input<(row: T) => string | number>();
  multiSelect = input(true);
  rowHeight = input(48);

  selectionChange = output<T[]>();

  private selectedIds = signal<Set<string | number | T>>(new Set());

  displayedColumns = computed(() => ['select', ...this.columns().map((c) => c.key)]);

  selectedRows = computed(() => {
    const ids = this.selectedIds();
    return this.data().filter((row) => ids.has(this.idOf(row)));
  });

  isAllSelected = computed(
    () => this.data().length > 0 && this.selectedIds().size === this.data().length,
  );

  isIndeterminate = computed(() => this.selectedIds().size > 0 && !this.isAllSelected());

  trackByFn = (_index: number, row: T) => this.idOf(row);

  private sortState = signal<Sort>({ active: '', direction: '' });

  sortedData = computed(() => {
    const rows = this.data();
    const { active, direction } = this.sortState();
    if (!active || !direction) {
      return rows;
    }
    const key = active as keyof T;
    const isAsc = direction === 'asc';
    return [...rows].sort((a, b) => this.compare(a[key], b[key], isAsc));
  });

  onSortChange(sort: Sort): void {
    this.sortState.set(sort);
  }

  private compare(a: T[keyof T], b: T[keyof T], isAsc: boolean): number {
    if (a == null && b == null) return 0;
    if (a == null) return isAsc ? -1 : 1;
    if (b == null) return isAsc ? 1 : -1;
    return (a < b ? -1 : a > b ? 1 : 0) * (isAsc ? 1 : -1);
  }

  isSelected(row: T): boolean {
    return this.selectedIds().has(this.idOf(row));
  }

  toggleRow(row: T): void {
    const id = this.idOf(row);
    const next = new Set(this.selectedIds());
    if (next.has(id)) {
      next.delete(id);
    } else {
      if (!this.multiSelect()) {
        next.clear();
      }
      next.add(id);
    }
    this.selectedIds.set(next);
    this.selectionChange.emit(this.selectedRows());
  }

  toggleAll(): void {
    this.selectedIds.set(
      this.isAllSelected() ? new Set() : new Set(this.data().map((row) => this.idOf(row))),
    );
    this.selectionChange.emit(this.selectedRows());
  }

  getCellValue(row: T, col: ColumnDef<T>): string {
    const value = row[col.key];
    return col.formatter ? col.formatter(value, row) : String(value ?? '');
  }

  private idOf(row: T): string | number | T {
    const fn = this.rowId();
    return fn ? fn(row) : row;
  }
}
