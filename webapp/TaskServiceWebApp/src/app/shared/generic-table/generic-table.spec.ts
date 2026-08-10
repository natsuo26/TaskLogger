import { ComponentFixture, TestBed } from '@angular/core/testing';

import { ColumnDef, GenericTable } from './generic-table';

interface TestRow {
  id: number;
  name: string;
}

describe('GenericTable', () => {
  let component: GenericTable<TestRow>;
  let fixture: ComponentFixture<GenericTable<TestRow>>;

  const rows: TestRow[] = [
    { id: 1, name: 'Alpha' },
    { id: 2, name: 'Beta' },
  ];
  const columns: ColumnDef<TestRow>[] = [{ key: 'name', header: 'Name' }];

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [GenericTable],
    }).compileComponents();

    fixture = TestBed.createComponent(GenericTable<TestRow>);
    component = fixture.componentInstance;
    fixture.componentRef.setInput('data', rows);
    fixture.componentRef.setInput('columns', columns);
    fixture.componentRef.setInput('rowId', (row: TestRow) => row.id);
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('emits selected rows on toggle', () => {
    let emitted: TestRow[] | undefined;
    component.selectionChange.subscribe((rows) => (emitted = rows));

    component.toggleRow(rows[0]);

    expect(component.isSelected(rows[0])).toBe(true);
    expect(emitted).toEqual([rows[0]]);
  });

  it('selects and clears all rows', () => {
    component.toggleAll();
    expect(component.isAllSelected()).toBe(true);

    component.toggleAll();
    expect(component.selectedRows()).toEqual([]);
  });
});
