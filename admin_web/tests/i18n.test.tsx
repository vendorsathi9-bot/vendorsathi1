import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import { LocaleProvider, useLocale } from '../src/localization/LocaleProvider';
import { LOCALES, translations } from '../src/localization/translations';

function Probe() {
  const { locale, setLocale, t } = useLocale();
  return (
    <div>
      <span data-testid="locale">{locale}</span>
      <span data-testid="title">{t('overview.title')}</span>
      <button type="button" onClick={() => setLocale('kn')}>
        kn
      </button>
    </div>
  );
}

describe('i18n', () => {
  it('has complete en/kn/hi keys with no missing production translations', () => {
    const enKeys = Object.keys(translations.en).sort();
    for (const locale of LOCALES) {
      const keys = Object.keys(translations[locale]).sort();
      expect(keys).toEqual(enKeys);
      for (const key of enKeys) {
        const value = translations[locale][key as keyof typeof translations.en];
        expect(typeof value).toBe('string');
        expect(value.trim().length).toBeGreaterThan(0);
      }
    }
  });

  it('switches locale and persists selection', async () => {
    const user = userEvent.setup();
    render(
      <LocaleProvider>
        <Probe />
      </LocaleProvider>,
    );

    expect(screen.getByTestId('locale')).toHaveTextContent('en');
    await user.click(screen.getByRole('button', { name: 'kn' }));
    expect(screen.getByTestId('locale')).toHaveTextContent('kn');
    expect(screen.getByTestId('title')).toHaveTextContent(translations.kn['overview.title']);
    expect(window.localStorage.getItem('vendorsaathi.admin.locale')).toBe('kn');
  });
});
