import { ComponentFixture, TestBed } from '@angular/core/testing';

import { GenericTableToolbar } from './generic-table-toolbar';

interface TestRow {
  id: number;
  name: string;
}

describe('GenericTableToolbar', () => {
  let component: GenericTableToolbar<TestRow>;
  let fixture: ComponentFixture<GenericTableToolbar<TestRow>>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [GenericTableToolbar],
    }).compileComponents();

    fixture = TestBed.createComponent(GenericTableToolbar<TestRow>);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('emits add without requiring a selection', () => {
    let emitted = false;
    component.add.subscribe(() => (emitted = true));

    component.onAdd();

    expect(emitted).toBe(true);
  });

  it('only allows update with exactly one selected row', () => {
    fixture.componentRef.setInput('selectedRows', [{ id: 1, name: 'Alpha' }]);
    expect(component.canUpdate()).toBe(true);

    fixture.componentRef.setInput('selectedRows', [
      { id: 1, name: 'Alpha' },
      { id: 2, name: 'Beta' },
    ]);
    expect(component.canUpdate()).toBe(false);
  });

  it('emits delete with the selected rows', () => {
    const rows = [{ id: 1, name: 'Alpha' }];
    fixture.componentRef.setInput('selectedRows', rows);

    let emitted: TestRow[] | undefined;
    component.delete.subscribe((r) => (emitted = r));

    component.onDelete();

    expect(emitted).toEqual(rows);
  });
});
