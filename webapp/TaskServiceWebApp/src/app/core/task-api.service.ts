import { HttpClient } from '@angular/common/http';
import { Service, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { IssueType, Status, Task } from '../features/task-table/task';

const API_BASE_URL = 'http://localhost:48173';

export interface CreateTaskPayload {
  issueId: string;
  issueType: IssueType;
  title: string;
}

@Service()
export class TaskApiService {
  private readonly http = inject(HttpClient);

  listTasks(): Observable<Task[]> {
    return this.http.get<Task[]>(`${API_BASE_URL}/tasks`);
  }

  getTask(issueId: string): Observable<Task> {
    return this.http.get<Task>(`${API_BASE_URL}/tasks/${encodeURIComponent(issueId)}`);
  }

  createTask(payload: CreateTaskPayload): Observable<Task> {
    return this.http.post<Task>(`${API_BASE_URL}/tasks`, payload);
  }

  updateStatus(issueId: string, status: Status): Observable<Task> {
    return this.http.patch<Task>(
      `${API_BASE_URL}/tasks/${encodeURIComponent(issueId)}/status`,
      { status },
    );
  }

  updateTitle(issueId: string, title: string): Observable<Task> {
    return this.http.patch<Task>(
      `${API_BASE_URL}/tasks/${encodeURIComponent(issueId)}/title`,
      { title },
    );
  }

  updateIssueType(issueId: string, issueType: IssueType): Observable<Task> {
    return this.http.patch<Task>(
      `${API_BASE_URL}/tasks/${encodeURIComponent(issueId)}/type`,
      { issueType },
    );
  }

  addPRLink(issueId: string, prLink: string): Observable<Task> {
    return this.http.post<Task>(
      `${API_BASE_URL}/tasks/${encodeURIComponent(issueId)}/pr-links`,
      { prLink },
    );
  }
}
