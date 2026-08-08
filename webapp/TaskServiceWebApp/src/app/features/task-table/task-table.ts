import { Component, signal } from '@angular/core';

import { ColumnDef, GenericTable } from '../../shared/generic-table/generic-table';
import { GenericTableToolbar } from '../../shared/generic-table-toolbar/generic-table-toolbar';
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
