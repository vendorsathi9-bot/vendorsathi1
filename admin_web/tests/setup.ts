import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, vi } from 'vitest';

function ensureStorage(name: 'localStorage' | 'sessionStorage') {
  try {
    const storage = window[name];
    if (storage && typeof storage.clear === 'function' && typeof storage.getItem === 'function') return;
  } catch {
    // jsdom can throw for opaque origins; fall through to shim.
  }
  const store = new Map<string, string>();
  const shim: Storage = {
    get length() {
      return store.size;
    },
    clear() {
      store.clear();
    },
    getItem(key: string) {
      return store.has(key) ? store.get(key)! : null;
    },
    key(index: number) {
      return Array.from(store.keys())[index] ?? null;
    },
    removeItem(key: string) {
      store.delete(key);
    },
    setItem(key: string, value: string) {
      store.set(key, String(value));
    },
  };
  Object.defineProperty(window, name, { value: shim, configurable: true, writable: true });
}

ensureStorage('localStorage');
ensureStorage('sessionStorage');
Object.defineProperty(globalThis, 'localStorage', { value: window.localStorage, configurable: true, writable: true });
Object.defineProperty(globalThis, 'sessionStorage', { value: window.sessionStorage, configurable: true, writable: true });

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  window.sessionStorage.clear();
  window.localStorage.clear();
});
