import { useCallback, useEffect, useMemo, useState } from 'react';

import type { Locale } from '../localization/translations';

export const TAP_TO_READ_STORAGE_KEY = 'vendorsaathi.admin.tap_to_read.enabled';
export const TAP_TO_READ_RATE_KEY = 'vendorsaathi.admin.tap_to_read.rate';
export const TAP_TO_READ_MIN_RATE = 0.5;
export const TAP_TO_READ_MAX_RATE = 2;

const LABEL_SELECTOR =
  'button, a, [role="button"], summary, [data-tap-to-read]';
const SENSITIVE_SELECTOR =
  '[data-sensitive="true"], input[type="password"], [autocomplete="current-password"]';

function readStoredBoolean(key: string): boolean {
  if (typeof window === 'undefined') return false;
  try {
    return window.localStorage.getItem(key) === 'true';
  } catch {
    return false;
  }
}

function readStoredRate(): number {
  if (typeof window === 'undefined') return 1;
  try {
    const stored = Number(window.localStorage.getItem(TAP_TO_READ_RATE_KEY));
    if (Number.isFinite(stored) && stored >= TAP_TO_READ_MIN_RATE && stored <= TAP_TO_READ_MAX_RATE) {
      return stored;
    }
  } catch {
    // Storage can be unavailable in private or embedded contexts.
  }
  return 1;
}

export function speechLanguageFor(locale: Locale): string {
  if (locale === 'kn') return 'kn-IN';
  if (locale === 'hi') return 'hi-IN';
  return 'en-IN';
}

function speechSynthesisAvailable(): boolean {
  return (
    typeof window !== 'undefined' &&
    typeof window.speechSynthesis !== 'undefined' &&
    typeof window.SpeechSynthesisUtterance !== 'undefined'
  );
}

export interface TapToReadOptions {
  sensitive?: boolean;
}

export interface TapToReadController {
  enabled: boolean;
  available: boolean;
  rate: number;
  setEnabled: (enabled: boolean) => void;
  setRate: (rate: number) => void;
  stop: () => void;
  speak: (label: string, options?: TapToReadOptions) => void;
  announceFromEvent: (target: EventTarget | null) => void;
}

/**
 * Optional, off-by-default Tap-to-Read for the admin dashboard.
 *
 * It is independent of authentication and navigation: click handling only
 * reads the already-activated control after its normal action has run. It
 * never calls preventDefault, so keyboard and TalkBack/screen-reader flows are
 * unaffected. Sensitive controls are always excluded.
 */
export function useTapToRead(locale: Locale): TapToReadController {
  const [enabled, setEnabledState] = useState(() =>
    readStoredBoolean(TAP_TO_READ_STORAGE_KEY),
  );
  const [rate, setRateState] = useState(readStoredRate);
  const available = useMemo(speechSynthesisAvailable, []);

  useEffect(() => {
    try {
      window.localStorage.setItem(TAP_TO_READ_STORAGE_KEY, String(enabled));
    } catch {
      // Preference persistence is best-effort.
    }
    if (!enabled) {
      window.speechSynthesis?.cancel();
    }
  }, [enabled]);

  useEffect(() => {
    try {
      window.localStorage.setItem(TAP_TO_READ_RATE_KEY, String(rate));
    } catch {
      // Preference persistence is best-effort.
    }
  }, [rate]);

  useEffect(() => {
    return () => {
      window.speechSynthesis?.cancel();
    };
  }, []);

  const stop = useCallback(() => {
    window.speechSynthesis?.cancel();
  }, []);

  const speak = useCallback(
    (label: string, options?: TapToReadOptions) => {
      const text = label.trim();
      if (!enabled || !available || options?.sensitive || text.length === 0) {
        return;
      }
      try {
        const synthesis = window.speechSynthesis;
        synthesis.cancel();
        const utterance = new window.SpeechSynthesisUtterance(text);
        utterance.lang = speechLanguageFor(locale);
        utterance.rate = Math.min(
          TAP_TO_READ_MAX_RATE,
          Math.max(TAP_TO_READ_MIN_RATE, rate),
        );
        synthesis.speak(utterance);
      } catch {
        // A browser without a working speech engine must not break the page.
      }
    },
    [available, enabled, locale, rate],
  );

  const announceFromEvent = useCallback(
    (target: EventTarget | null) => {
      if (!enabled || !(target instanceof Element)) return;
      if (target.closest(SENSITIVE_SELECTOR)) return;
      const control = target.closest(LABEL_SELECTOR);
      if (!control || control.closest(SENSITIVE_SELECTOR)) return;
      if (control.matches(':disabled, [aria-disabled="true"]')) return;
      const label =
        control.getAttribute('data-tap-to-read') ||
        control.getAttribute('aria-label') ||
        control.textContent ||
        '';
      speak(label);
    },
    [enabled, speak],
  );

  const setEnabled = useCallback((next: boolean) => {
    setEnabledState(next);
  }, []);

  const setRate = useCallback((next: number) => {
    if (!Number.isFinite(next)) return;
    setRateState(
      Math.min(TAP_TO_READ_MAX_RATE, Math.max(TAP_TO_READ_MIN_RATE, next)),
    );
  }, []);

  return {
    enabled,
    available,
    rate,
    setEnabled,
    setRate,
    stop,
    speak,
    announceFromEvent,
  };
}
