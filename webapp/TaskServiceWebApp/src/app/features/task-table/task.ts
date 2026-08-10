export type IssueType = 'Defect' | 'Maintenance' | 'Action' | 'Story' | 'Spike';
export type Status = 'inWork' | 'impeded' | 'rejected' | 'testing' | 'completed';

export interface Task {
  issueId: string;
  issueType: IssueType;
  title: string;
  status: Status;
  prLinks?: string[];
  dateOfLogCreation: string;
  dateOfCompletion?: string;
}
