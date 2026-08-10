import { Component, computed, signal } from '@angular/core';

import { ColumnDef, GenericTable } from '../../shared/generic-table/generic-table';
import {
  DateRangeFilter,
  GenericTableToolbar,
} from '../../shared/generic-table-toolbar/generic-table-toolbar';
import { MOCK_TASKS } from './mock-tasks';
import { Task } from './task';

let nextId = MOCK_TASKS.length + 1;

function mockTask(): Task {
  const issueId = `TASK-${nextId++}`;
  return {
    issueId,
    issueType: 'Action',
    title: 'New task',
    status: 'inWork',
    dateOfLogCreation: new Date().toISOString(),
  };
}

@Component({
  selector: 'app-task-table',
  imports: [GenericTable, GenericTableToolbar],
  templateUrl: './task-table.html',
  styleUrl: './task-table.scss',
})
export class TaskTable {
  tasks = signal<Task[]>(MOCK_TASKS);

  selectedTasks = signal<Task[]>([]);

  searchTerm = signal('');
  dateRange = signal<DateRangeFilter>({ from: null, to: null });
  columnFilters = signal<Record<string, string>>({});

  filteredTasks = computed(() => {
    let rows = this.tasks();

    const term = this.searchTerm().trim().toLowerCase();
    if (term) {
      rows = rows.filter((task) =>
        [task.issueId, task.issueType, task.title, task.status].some((value) =>
          value.toLowerCase().includes(term),
        ),
      );
    }

    const activeColumnFilters = Object.entries(this.columnFilters()).filter(
      ([, value]) => value.trim() !== '',
    );
    if (activeColumnFilters.length) {
      rows = rows.filter((task) =>
        activeColumnFilters.every(([key, value]) => {
          const col = this.columns.find((c) => c.key === key);
          const raw = task[key as keyof Task];
          const text = col?.formatter ? col.formatter(raw as never, task) : String(raw ?? '');
          return text.toLowerCase().includes(value.trim().toLowerCase());
        }),
      );
    }

    const { from, to } = this.dateRange();
    if (from || to) {
      rows = rows.filter((task) => {
        const created = new Date(task.dateOfLogCreation).getTime();
        if (from && created < from.getTime()) return false;
        if (to && created > to.getTime()) return false;
        return true;
      });
    }

    return rows;
  });

  columns: ColumnDef<Task>[] = [
    { key: 'issueId', header: 'ID' },
    { key: 'issueType', header: 'Type' },
    { key: 'title', header: 'Title' },
    { key: 'status', header: 'Status' },
    {
      key: 'dateOfLogCreation',
      header: 'Created',
      formatter: (value) => new Date(value as string).toLocaleDateString(),
    },
  ];

  rowId = (task: Task) => task.issueId;

  onSelectionChange(rows: Task[]): void {
    this.selectedTasks.set(rows);
  }

  onSearchChange(term: string): void {
    this.searchTerm.set(term);
  }

  onDateRangeChange(range: DateRangeFilter): void {
    this.dateRange.set(range);
  }

  onColumnFiltersChange(filters: Record<string, string>): void {
    this.columnFilters.set(filters);
  }

  onAdd(): void {
    this.tasks.update((list) => [...list, mockTask()]);
  }

  onUpdate([task]: Task[]): void {
    this.tasks.update((list) =>
      list.map((t) => (t.issueId === task.issueId ? { ...t, title: `${t.title} (updated)` } : t)),
    );
  }

  onDelete(rows: Task[]): void {
    const ids = new Set(rows.map((t) => t.issueId));
    this.tasks.update((list) => list.filter((t) => !ids.has(t.issueId)));
  }
}
