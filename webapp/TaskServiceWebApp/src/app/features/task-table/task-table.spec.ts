import { ComponentFixture, TestBed } from '@angular/core/testing';

import { TaskTable } from './task-table';

describe('TaskTable', () => {
  let component: TaskTable;
  let fixture: ComponentFixture<TaskTable>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [TaskTable],
    }).compileComponents();

    fixture = TestBed.createComponent(TaskTable);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('adds a task', () => {
    const before = component.tasks().length;
    component.onAdd();
    expect(component.tasks().length).toBe(before + 1);
  });

  it('deletes selected tasks', () => {
    const [first] = component.tasks();
    component.onDelete([first]);
    expect(component.tasks().some((t) => t.issueId === first.issueId)).toBe(false);
  });

  it('updates the selected task title', () => {
    const [first] = component.tasks();
    component.onUpdate([first]);
    expect(component.tasks()[0].title).toContain('(updated)');
  });
});
