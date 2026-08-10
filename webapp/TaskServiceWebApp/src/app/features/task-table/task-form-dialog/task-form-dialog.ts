import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogModule, MatDialogRef } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { firstValueFrom } from 'rxjs';

import { TaskApiService } from '../../../core/task-api.service';
import { IssueType, Status, Task } from '../task';

export interface TaskFormDialogData {
  mode: 'create' | 'edit';
  task?: Task;
}

interface TaskFormValue {
  issueId: string;
  issueType: IssueType;
  title: string;
  status: Status;
  prLink: string;
}

@Component({
  selector: 'app-task-form-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule,
    MatButtonModule,
  ],
  templateUrl: './task-form-dialog.html',
  styleUrl: './task-form-dialog.scss',
})
export class TaskFormDialog {
  protected readonly data = inject<TaskFormDialogData>(MAT_DIALOG_DATA);
  protected readonly dialogRef = inject(MatDialogRef<TaskFormDialog, Task | undefined>);
  private readonly taskApi = inject(TaskApiService);

  protected readonly issueTypes: IssueType[] = [
    'Defect',
    'Maintenance',
    'Action',
    'Story',
    'Spike',
  ];
  protected readonly statuses: Status[] = [
    'inWork',
    'impeded',
    'rejected',
    'testing',
    'completed',
  ];
  protected readonly statusLabels: Record<Status, string> = {
    inWork: 'In Work',
    impeded: 'Impeded',
    rejected: 'Rejected',
    testing: 'Testing',
    completed: 'Completed',
  };

  protected readonly saving = signal(false);
  protected readonly errorMessage = signal<string | null>(null);

  protected readonly form = new FormGroup({
    issueId: new FormControl(this.data.task?.issueId ?? '', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    issueType: new FormControl<IssueType>(this.data.task?.issueType ?? 'Action', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    title: new FormControl(this.data.task?.title ?? '', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    status: new FormControl<Status>(this.data.task?.status ?? 'inWork', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    prLink: new FormControl('', { nonNullable: true }),
  });

  constructor() {
    if (this.data.mode === 'edit') {
      this.form.controls.issueId.disable();
    }
  }

  submit(): void {
    if (this.form.invalid || this.saving()) {
      this.form.markAllAsTouched();
      return;
    }

    this.errorMessage.set(null);
    this.saving.set(true);

    const value = this.form.getRawValue();

    if (this.data.mode === 'create') {
      this.taskApi
        .createTask({
          issueId: value.issueId.trim(),
          issueType: value.issueType,
          title: value.title.trim(),
        })
        .subscribe({
          next: (task) => this.dialogRef.close(task),
          error: (err: unknown) => this.handleError(err),
        });
      return;
    }

    void this.submitEdit(value);
  }

  cancel(): void {
    this.dialogRef.close();
  }

  private async submitEdit(value: TaskFormValue): Promise<void> {
    let current = this.data.task!;

    try {
      if (value.title.trim() !== current.title) {
        current = await firstValueFrom(
          this.taskApi.updateTitle(current.issueId, value.title.trim()),
        );
      }
      if (value.issueType !== current.issueType) {
        current = await firstValueFrom(
          this.taskApi.updateIssueType(current.issueId, value.issueType),
        );
      }
      if (value.status !== current.status) {
        current = await firstValueFrom(this.taskApi.updateStatus(current.issueId, value.status));
      }
      if (value.prLink.trim()) {
        current = await firstValueFrom(
          this.taskApi.addPRLink(current.issueId, value.prLink.trim()),
        );
      }
      this.saving.set(false);
      this.dialogRef.close(current);
    } catch (err) {
      this.handleError(err);
    }
  }

  private handleError(err: unknown): void {
    this.saving.set(false);
    if (err instanceof HttpErrorResponse && typeof err.error?.error === 'string') {
      this.errorMessage.set(err.error.error);
    } else {
      this.errorMessage.set('Something went wrong. Please try again.');
    }
  }
}
