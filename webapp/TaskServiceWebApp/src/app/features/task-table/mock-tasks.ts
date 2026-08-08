import { IssueType, Status, Task } from './task';

const ISSUE_TYPES: IssueType[] = ['Defect', 'Maintenance', 'Action', 'Story', 'Spike'];
const STATUSES: Status[] = ['inWork', 'impeded', 'rejected', 'testing', 'completed'];

const TITLE_WORDS = [
  'Fix',
  'Refactor',
  'Add',
  'Remove',
  'Investigate',
  'Optimize',
  'Document',
  'Migrate',
  'Update',
  'Review',
];

const TITLE_SUBJECTS = [
  'login flow',
  'CSV export',
  'virtual scroll',
  'task table',
  'API client',
  'auth middleware',
  'error handling',
  'build pipeline',
  'unit tests',
  'dashboard layout',
  'theme tokens',
  'icon set',
];

function generateTask(index: number): Task {
  const issueType = ISSUE_TYPES[index % ISSUE_TYPES.length];
  const status = STATUSES[index % STATUSES.length];
  const word = TITLE_WORDS[index % TITLE_WORDS.length];
  const subject = TITLE_SUBJECTS[(index * 3) % TITLE_SUBJECTS.length];
  const createdAt = new Date(Date.UTC(2026, 0, 1 + (index % 220), 9, 0, 0));

  const task: Task = {
    issueId: `TASK-${index}`,
    issueType,
    title: `${word} ${subject}`,
    status,
    dateOfLogCreation: createdAt.toISOString(),
  };

  if (index % 7 === 0) {
    task.prLinks = [`https://github.com/example/repo/pull/${1000 + index}`];
  }

  if (status === 'completed') {
    const completedAt = new Date(createdAt);
    completedAt.setUTCDate(completedAt.getUTCDate() + (index % 10) + 1);
    task.dateOfCompletion = completedAt.toISOString();
  }

  return task;
}

export const MOCK_TASKS: Task[] = Array.from({ length: 500 }, (_, i) => generateTask(i + 1));
