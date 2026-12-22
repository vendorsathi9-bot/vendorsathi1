import { useState, type FormEvent } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';

import { ApiError } from '../../core/api/client';
import { useAuth } from '../../core/auth/AuthProvider';
import { useLocale } from '../../localization/LocaleProvider';

function isValidEmail(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value);
}

export function LoginPage() {
  const { login } = useAuth();
  const { t } = useLocale();
  const navigate = useNavigate();
  const location = useLocation();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [fieldErrors, setFieldErrors] = useState<{ email?: string; password?: string }>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const from = (location.state as { from?: string } | null)?.from;
  const returnTo = typeof from === 'string' && from.startsWith('/') ? from : '/';

  const validate = () => {
    const nextErrors: { email?: string; password?: string } = {};
    const trimmedEmail = email.trim();

    if (!trimmedEmail) nextErrors.email = t('auth.requiredEmail');
    else if (!isValidEmail(trimmedEmail)) nextErrors.email = t('auth.invalidEmail');

    if (!password) nextErrors.password = t('auth.requiredPassword');

    setFieldErrors(nextErrors);
    return Object.keys(nextErrors).length === 0;
  };

  const onSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setFormError(null);
    if (!validate()) return;

    setSubmitting(true);
    try {
      const user = await login(email.trim(), password);
      if (user.roles.includes('super_admin')) {
        navigate(returnTo, { replace: true });
      } else {
        setFormError(null);
      }
    } catch (error) {
      if (error instanceof ApiError) {
        if (error.status === 401 || error.code === 'INVALID_CREDENTIALS') {
          setFormError(t('auth.invalidCredentials'));
        } else {
          setFormError(error.message || t('auth.genericError'));
        }
      } else {
        setFormError(t('auth.genericError'));
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <main className="flex min-h-screen items-center justify-center bg-brand-cream px-4 py-12">
      <div className="w-full max-w-md">
        <div className="mb-8 text-center">
          <img
            src="/assets/branding/weblogo.webp"
            alt="VendorSaathi logo"
            className="h-12 w-auto mb-4"
            style={{ width: 48, height: 48 }}
            loading="lazy"
            aria-label="VendorSaathi"
          />
          <p className="text-sm font-semibold uppercase tracking-[0.2em] text-brand-brown">{t('app.brand')}</p>
          <h1 className="mt-3 text-3xl font-semibold text-brand-espresso">{t('auth.title')}</h1>
          <p className="mt-3 text-sm leading-6 text-brand-brown">{t('auth.subtitle')}</p>
        </div>

        <section className="card-surface p-6 sm:p-8" aria-labelledby="login-title">
          <h2 id="login-title" className="sr-only">
            {t('auth.title')}
          </h2>

          <form className="space-y-5" onSubmit={onSubmit} noValidate>
            <div>
              <label htmlFor="email" className="mb-2 block text-sm font-medium text-brand-espresso">
                {t('auth.email')}
              </label>
              <input
                id="email"
                name="email"
                type="email"
                autoComplete="email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                className="w-full rounded-2xl border border-brand-border bg-brand-white px-4 py-3 text-sm text-brand-espresso placeholder:text-brand-brown/70"
                aria-invalid={fieldErrors.email ? 'true' : 'false'}
                aria-describedby={fieldErrors.email ? 'email-error' : undefined}
              />
              {fieldErrors.email ? (
                <p id="email-error" className="mt-2 text-sm text-red-700" role="status">
                  {fieldErrors.email}
                </p>
              ) : null}
            </div>

            <div>
              <label htmlFor="password" className="mb-2 block text-sm font-medium text-brand-espresso">
                {t('auth.password')}
              </label>
              <div className="relative">
                <input
                  id="password"
                  name="password"
                  type={showPassword ? 'text' : 'password'}
                  autoComplete="current-password"
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  className="w-full rounded-2xl border border-brand-border bg-brand-white px-4 py-3 pr-24 text-sm text-brand-espresso placeholder:text-brand-brown/70"
                  aria-invalid={fieldErrors.password ? 'true' : 'false'}
                  aria-describedby={fieldErrors.password ? 'password-error' : undefined}
                />
                <button
                  type="button"
                  onClick={() => setShowPassword((value) => !value)}
                  className="absolute inset-y-0 right-2 my-auto h-9 rounded-full px-3 text-xs font-semibold text-brand-brown hover:bg-brand-soft"
                >
                  {showPassword ? t('auth.hidePassword') : t('auth.showPassword')}
                </button>
              </div>
              {fieldErrors.password ? (
                <p id="password-error" className="mt-2 text-sm text-red-700" role="status">
                  {fieldErrors.password}
                </p>
              ) : null}
            </div>

            {formError ? (
              <div className="rounded-2xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800" role="alert">
                {formError}
              </div>
            ) : null}

            <button
              type="submit"
              disabled={submitting}
              className="inline-flex w-full items-center justify-center rounded-full bg-brand-yellow px-5 py-3 text-sm font-semibold text-brand-espresso transition hover:bg-brand-yellow-dark disabled:cursor-not-allowed disabled:opacity-60"
            >
              {submitting ? t('auth.submitting') : t('auth.submit')}
            </button>
          </form>
        </section>
      </div>
    </main>
  );
}
