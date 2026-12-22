import { useState } from 'react';
import { NavLink, Outlet, useLocation } from 'react-router-dom';

import { useTapToRead } from '../../accessibility/useTapToRead';
import { useAuth } from '../../core/auth/AuthProvider';
import { cn } from '../../lib/cn';
import { useLocale } from '../../localization/LocaleProvider';
import { LOCALES, type TranslationKey } from '../../localization/translations';

interface NavItem {
  to: string;
  labelKey: TranslationKey;
  implemented: boolean;
  end?: boolean;
}

const navItems: NavItem[] = [
  { to: '/', labelKey: 'nav.overview', implemented: true, end: true },
  { to: '/customers', labelKey: 'nav.customers', implemented: true },
  { to: '/vendors', labelKey: 'nav.vendors', implemented: true },
  { to: '/agents', labelKey: 'nav.agents', implemented: true },
  { to: '/products', labelKey: 'nav.products', implemented: true },
  { to: '/categories', labelKey: 'nav.categories', implemented: true },
  { to: '/orders', labelKey: 'nav.orders', implemented: true },
  { to: '/deliveries', labelKey: 'nav.deliveries', implemented: true },
  { to: '/reviews', labelKey: 'nav.reviews', implemented: true },
  { to: '/finance', labelKey: 'nav.finance', implemented: true },
  { to: '/audit', labelKey: 'nav.audit', implemented: true },
  { to: '/settings', labelKey: 'nav.settings', implemented: true },
];

function pageTitle(pathname: string): TranslationKey {
  const found = navItems.find((item) => {
    if (item.to === '/') return pathname === '/';
    return pathname === item.to || pathname.startsWith(`${item.to}/`);
  });
  return found?.labelKey ?? 'nav.overview';
}

function LanguageSwitcher() {
  const { locale, setLocale, t } = useLocale();
  return (
    <label className="flex items-center gap-2 text-sm text-brand-brown">
      <span className="sr-only md:not-sr-only">{t('app.language')}</span>
      <select
        aria-label={t('app.language')}
        value={locale}
        onChange={(event) => setLocale(event.target.value as (typeof LOCALES)[number])}
        className="rounded-full border border-brand-border bg-brand-white px-3 py-2 text-sm text-brand-espresso"
      >
        {LOCALES.map((value) => (
          <option key={value} value={value}>
            {t(`lang.${value}`)}
          </option>
        ))}
      </select>
    </label>
  );
}

export function AdminLayout() {
  const [mobileOpen, setMobileOpen] = useState(false);
  const { locale, t } = useLocale();
  const tapToRead = useTapToRead(locale);
  const { user, logout } = useAuth();
  const location = useLocation();
  const titleKey = pageTitle(location.pathname);
  const tapToReadTitle = tapToRead.available
    ? t(tapToRead.enabled ? 'a11y.enabled' : 'a11y.disabled')
    : t('a11y.unavailable');

  const nav = (
    <nav aria-label="Admin navigation" className="flex flex-1 flex-col gap-1 px-4 py-4">
      {navItems.map((item) => (
        <NavLink
          key={item.to}
          to={item.to}
          end={item.end}
          onClick={() => setMobileOpen(false)}
          className={({ isActive }) =>
            cn(
              'flex items-center justify-between rounded-2xl px-4 py-3 text-sm font-medium transition',
              isActive
                ? 'bg-brand-soft text-brand-espresso'
                : 'text-brand-brown hover:bg-brand-cream hover:text-brand-espresso',
            )
          }
        >
          <span>{t(item.labelKey)}</span>
          {!item.implemented ? (
            <span className="rounded-full bg-brand-cream px-2 py-0.5 text-[11px] font-semibold text-brand-brown">
              {t('app.comingSoon')}
            </span>
          ) : null}
        </NavLink>
      ))}
    </nav>
  );

  return (
    <div
      className="min-h-screen bg-brand-cream text-brand-espresso"
      onClick={(event) => tapToRead.announceFromEvent(event.target)}
    >
      <a
        href="#main-content"
        className="sr-only z-[100] rounded-full bg-brand-espresso px-5 py-3 text-sm font-semibold text-brand-cream focus:not-sr-only focus:fixed focus:left-4 focus:top-4"
      >
        {t('app.skip')}
      </a>

      <div className="lg:flex">
        <aside className="hidden w-72 shrink-0 border-r border-brand-border bg-brand-white lg:fixed lg:inset-y-0 lg:flex lg:flex-col">
          <div className="border-b border-brand-border px-6 py-6">
            <div className="flex items-center gap-3">
              <img
                src="/assets/branding/weblogo.webp"
                alt="VendorSaathi logo"
                className="h-8 w-auto"
                style={{ width: 32, height: 32 }}
                loading="lazy"
                aria-label="VendorSaathi"
              />
              <p className="text-lg font-semibold text-brand-espresso">{t('app.brand')}</p>
              <p className="mt-1 text-sm text-brand-brown">{t('app.admin')}</p>
            </div>
          </div>
          {nav}
        </aside>

        {mobileOpen ? (
          <div className="fixed inset-0 z-50 lg:hidden" role="dialog" aria-modal="true">
            <button
              type="button"
              className="absolute inset-0 bg-brand-espresso/30"
              aria-label={t('app.closeMenu')}
              onClick={() => setMobileOpen(false)}
            />
            <aside className="absolute inset-y-0 left-0 flex w-72 max-w-[85vw] flex-col border-r border-brand-border bg-brand-white shadow-lift">
              <div className="flex items-center justify-between border-b border-brand-border px-6 py-5">
                <div className="flex items-center gap-3">
                  <img
                    src="/assets/branding/weblogo.webp"
                    alt="VendorSaathi logo"
                    className="h-6 w-auto"
                    style={{ width: 24, height: 24 }}
                    loading="lazy"
                    aria-label="VendorSaathi"
                  />
                  <p className="text-lg font-semibold text-brand-espresso">{t('app.brand')}</p>
                  <p className="text-sm text-brand-brown">{t('app.admin')}</p>
                </div>
                <button
                  type="button"
                  className="rounded-full border border-brand-border px-3 py-2 text-sm text-brand-brown"
                  onClick={() => setMobileOpen(false)}
                >
                  {t('app.closeMenu')}
                </button>
              </div>
              {nav}
            </aside>
          </div>
        ) : null}

        <div className="min-h-screen flex-1 lg:pl-72">
          <header className="sticky top-0 z-30 border-b border-brand-border/80 bg-brand-cream/95 backdrop-blur">
            <div className="mx-auto flex max-w-8xl items-center justify-between gap-4 px-4 py-4 sm:px-6 lg:px-8">
              <div className="flex items-center gap-3">
                <button
                  type="button"
                  className="rounded-full border border-brand-border bg-brand-white px-3 py-2 text-sm text-brand-brown lg:hidden"
                  onClick={() => setMobileOpen(true)}
                  aria-label={t('app.openMenu')}
                >
                  Menu
                </button>
                <div>
                  <p className="text-xs font-semibold uppercase tracking-[0.2em] text-brand-brown">
                    {t('app.admin')}
                  </p>
                  <h1 className="text-xl font-semibold text-brand-espresso sm:text-2xl">{t(titleKey)}</h1>
                </div>
              </div>

              <div className="flex items-center gap-3">
                <LanguageSwitcher />
                <div className="flex items-center gap-1 rounded-full border border-brand-border bg-brand-white px-2 py-1">
                  <button
                    type="button"
                    aria-pressed={tapToRead.enabled}
                    aria-label={t('a11y.tapToRead')}
                    title={tapToReadTitle}
                    onClick={() => tapToRead.setEnabled(!tapToRead.enabled)}
                    className={cn(
                      'rounded-full px-3 py-1 text-xs font-semibold transition',
                      tapToRead.enabled
                        ? 'bg-brand-yellow text-brand-espresso'
                        : 'text-brand-brown hover:bg-brand-cream',
                    )}
                  >
                    {t('a11y.tapToRead')}
                  </button>
                  {tapToRead.enabled ? (
                    <>
                      <label className="sr-only" htmlFor="tap-to-read-rate">
                        {t('a11y.speechRate')}
                      </label>
                      <select
                        id="tap-to-read-rate"
                        aria-label={t('a11y.speechRate')}
                        value={tapToRead.rate}
                        onChange={(event) =>
                          tapToRead.setRate(Number(event.target.value))
                        }
                        className="rounded-full border border-brand-border bg-brand-white px-2 py-1 text-xs text-brand-espresso"
                      >
                        <option value={0.5}>0.5x</option>
                        <option value={1}>1x</option>
                        <option value={1.5}>1.5x</option>
                        <option value={2}>2x</option>
                      </select>
                      <button
                        type="button"
                        aria-label={t('a11y.stop')}
                        title={t('a11y.stop')}
                        onClick={tapToRead.stop}
                        className="rounded-full px-2 py-1 text-xs font-semibold text-brand-brown hover:bg-brand-cream"
                      >
                        ■
                      </button>
                    </>
                  ) : null}
                </div>
                <div className="hidden text-right sm:block">
                  <p className="text-sm font-medium text-brand-espresso">{user?.name || user?.email}</p>
                  <p className="text-xs text-brand-brown">{user?.email}</p>
                </div>
                <button
                  type="button"
                  onClick={() => void logout()}
                  className="rounded-full border border-brand-border bg-brand-white px-4 py-2 text-sm font-medium text-brand-espresso transition hover:bg-brand-soft"
                >
                  {t('app.logout')}
                </button>
              </div>
            </div>
          </header>

          <main id="main-content" tabIndex={-1} className="mx-auto max-w-8xl px-4 py-6 focus:outline-none sm:px-6 lg:px-8 lg:py-8">
            <Outlet />
          </main>
        </div>
      </div>
    </div>
  );
}
