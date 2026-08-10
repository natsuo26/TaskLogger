import { DOCUMENT, Service, computed, inject, signal } from '@angular/core';

export type ThemeMode = 'light' | 'dark';

const STORAGE_KEY = 'theme';

@Service()
export class ThemeService {
  private readonly document = inject(DOCUMENT);
  private readonly mode = signal<ThemeMode>(this.readInitialMode());

  readonly current = this.mode.asReadonly();
  readonly isDark = computed(() => this.mode() === 'dark');

  constructor() {
    this.applyToDom(this.mode());
  }

  toggle(): void {
    this.set(this.mode() === 'dark' ? 'light' : 'dark');
  }

  set(mode: ThemeMode): void {
    this.mode.set(mode);
    this.applyToDom(mode);
    this.safeStorageSet(STORAGE_KEY, mode);
  }

  private applyToDom(mode: ThemeMode): void {
    this.document.body.setAttribute('current-theme', mode);
  }

  private readInitialMode(): ThemeMode {
    const stored = this.safeStorageGet(STORAGE_KEY);
    if (stored === 'light' || stored === 'dark') {
      return stored;
    }
    return window.matchMedia?.('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
  }

  // Storage can be unavailable (Safari private mode, sandboxed iframes, some
  // test environments) without throwing on access, so this fails soft rather
  // than breaking theme switching.
  private safeStorageGet(key: string): string | null {
    try {
      return window.localStorage?.getItem(key) ?? null;
    } catch {
      return null;
    }
  }

  private safeStorageSet(key: string, value: string): void {
    try {
      window.localStorage?.setItem(key, value);
    } catch {
      // ignore
    }
  }
}
