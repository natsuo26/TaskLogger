import { Component, DestroyRef, computed, inject, input, output, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { MatToolbarModule } from '@angular/material/toolbar';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { MatTimepickerModule } from '@angular/material/timepicker';
import { MatBadgeModule } from '@angular/material/badge';
import { OverlayModule } from '@angular/cdk/overlay';

export interface DateRangeFilter {
  from: Date | null;
  to: Date | null;
}

export interface ToolbarColumn {
  key: string;
  header: string;
}

const FILTER_PANEL_CLOSE_ANIMATION_MS = 160;

@Component({
  selector: 'app-generic-table-toolbar',
  imports: [
    MatToolbarModule,
    MatButtonModule,
    MatIconModule,
    MatFormFieldModule,
    MatInputModule,
    MatDatepickerModule,
    MatTimepickerModule,
    MatBadgeModule,
    OverlayModule,
    FormsModule,
  ],
  templateUrl: './generic-table-toolbar.html',
  styleUrl: './generic-table-toolbar.scss',
})
export class GenericTableToolbar<T> {
  title = input('');
  selectedRows = input<T[]>([]);
  columns = input<ToolbarColumn[]>([]);

  add = output<void>();
  update = output<T[]>();
  delete = output<T[]>();
  searchChange = output<string>();
  dateRangeChange = output<DateRangeFilter>();
  columnFiltersChange = output<Record<string, string>>();

  canUpdate = computed(() => this.selectedRows().length === 1);
  canDelete = computed(() => this.selectedRows().length > 0);

  searchTerm = signal('');

  filterOpen = signal(false);
  filterClosing = signal(false);
  private closeTimeoutId?: ReturnType<typeof setTimeout>;

  columnFilters = signal<Record<string, string>>({});
  fromDate = signal<Date | null>(null);
  fromTime = signal<Date | null>(null);
  toDate = signal<Date | null>(null);
  toTime = signal<Date | null>(null);

  appliedColumnFilters = signal<Record<string, string>>({});
  appliedDateRange = signal<DateRangeFilter>({ from: null, to: null });
  hasActiveFilters = computed(
    () =>
      this.appliedDateRange().from !== null ||
      this.appliedDateRange().to !== null ||
      Object.values(this.appliedColumnFilters()).some((value) => value.trim() !== ''),
  );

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

  onSearchInput(value: string): void {
    this.searchTerm.set(value);
    this.searchChange.emit(value);
  }

  clearSearch(): void {
    this.onSearchInput('');
  }

  constructor() {
    inject(DestroyRef).onDestroy(() => clearTimeout(this.closeTimeoutId));
  }

  toggleFilterPanel(): void {
    if (this.filterOpen()) {
      this.closeFilterPanel();
    } else {
      clearTimeout(this.closeTimeoutId);
      this.filterClosing.set(false);
      this.filterOpen.set(true);
    }
  }

  closeFilterPanel(): void {
    if (!this.filterOpen() || this.filterClosing()) {
      return;
    }
    this.filterClosing.set(true);
    clearTimeout(this.closeTimeoutId);
    this.closeTimeoutId = setTimeout(() => {
      this.filterOpen.set(false);
      this.filterClosing.set(false);
    }, FILTER_PANEL_CLOSE_ANIMATION_MS);
  }

  onColumnFilterInput(key: string, value: string): void {
    this.columnFilters.update((filters) => ({ ...filters, [key]: value }));
  }

  applyFilters(): void {
    const range: DateRangeFilter = {
      from: this.combineDateAndTime(this.fromDate(), this.fromTime()),
      to: this.combineDateAndTime(this.toDate(), this.toTime(), true),
    };
    const filters = this.columnFilters();

    this.appliedDateRange.set(range);
    this.appliedColumnFilters.set(filters);
    this.dateRangeChange.emit(range);
    this.columnFiltersChange.emit(filters);
    this.closeFilterPanel();
  }

  clearFilters(): void {
    this.fromDate.set(null);
    this.fromTime.set(null);
    this.toDate.set(null);
    this.toTime.set(null);
    this.columnFilters.set({});

    this.appliedDateRange.set({ from: null, to: null });
    this.appliedColumnFilters.set({});
    this.dateRangeChange.emit({ from: null, to: null });
    this.columnFiltersChange.emit({});
  }

  private combineDateAndTime(date: Date | null, time: Date | null, endOfDay = false): Date | null {
    if (!date) {
      return null;
    }
    const combined = new Date(date);
    if (time) {
      combined.setHours(time.getHours(), time.getMinutes(), time.getSeconds(), 0);
    } else {
      combined.setHours(endOfDay ? 23 : 0, endOfDay ? 59 : 0, endOfDay ? 59 : 0, 0);
    }
    return combined;
  }
}
