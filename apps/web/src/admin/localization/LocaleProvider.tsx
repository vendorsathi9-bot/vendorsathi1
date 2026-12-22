import {
  createContext,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';

import {
  LOCALE_STORAGE_KEY,
  LOCALES,
  translations,
  type Locale,
  type TranslationKey,
} from './translations';

interface LocaleContextValue {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (key: TranslationKey) => string;
  formatNumber: (value: number) => string;
}

const LocaleContext = createContext<LocaleContextValue | null>(null);

function resolveInitialLocale(): Locale {
  if (typeof window === 'undefined') return 'en';
  const stored = window.localStorage.getItem(LOCALE_STORAGE_KEY);
  if (stored && LOCALES.includes(stored as Locale)) return stored as Locale;
  return 'en';
}

export function LocaleProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>(resolveInitialLocale);

  useEffect(() => {
    document.documentElement.lang = locale === 'kn' ? 'kn-IN' : locale === 'hi' ? 'hi-IN' : 'en-IN';
    window.localStorage.setItem(LOCALE_STORAGE_KEY, locale);
  }, [locale]);

  const value = useMemo<LocaleContextValue>(() => {
    const formatter = new Intl.NumberFormat(locale === 'kn' ? 'kn-IN' : locale === 'hi' ? 'hi-IN' : 'en-IN');

    return {
      locale,
      setLocale: (next) => {
        if (!LOCALES.includes(next)) return;
        setLocaleState(next);
      },
      t: (key) => {
        const valueForLocale = translations[locale][key];
        if (valueForLocale !== undefined) return valueForLocale;

        const fallback = translations.en[key];
        if (fallback !== undefined) {
          if (import.meta.env.DEV) {
            console.error(`Missing translation for key "${key}" in locale "${locale}"`);
          }
          return fallback;
        }

        throw new Error(`Missing translation key "${key}"`);
      },
      formatNumber: (value) => formatter.format(value),
    };
  }, [locale]);

  return <LocaleContext.Provider value={value}>{children}</LocaleContext.Provider>;
}

export function useLocale() {
  const context = useContext(LocaleContext);
  if (!context) {
    throw new Error('useLocale must be used within LocaleProvider');
  }
  return context;
}
