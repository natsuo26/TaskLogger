import { TestBed } from '@angular/core/testing';

import { ThemeService } from './theme.service';

describe('ThemeService', () => {
  let service: ThemeService;

  beforeEach(() => {
    TestBed.configureTestingModule({});
    service = TestBed.inject(ThemeService);
  });

  it('should be created', () => {
    expect(service).toBeTruthy();
  });

  it('toggles between light and dark and reflects on document.body', () => {
    const initial = service.current();
    service.toggle();

    expect(service.current()).not.toBe(initial);
    expect(document.body.getAttribute('current-theme')).toBe(service.current());
  });

  it('set() applies the given mode directly', () => {
    service.set('light');
    expect(service.current()).toBe('light');
    expect(document.body.getAttribute('current-theme')).toBe('light');

    service.set('dark');
    expect(service.current()).toBe('dark');
    expect(document.body.getAttribute('current-theme')).toBe('dark');
  });
});
