import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react';

import { useAuth } from '../../core/auth/AuthProvider';
import { useLocale } from '../../localization/LocaleProvider';
import type { TranslationKey } from '../../localization/translations';

export interface Category {
  id: string;
  name: string;
  slug: string;
  description: string | null;
  active: boolean;
  sort_order: number;
  created_at: string;
  updated_at: string;
}

interface CategoryForm {
  name: string;
  slug: string;
  description: string;
  sortOrder: string;
}

type FormField = keyof CategoryForm;
type FieldErrors = Partial<Record<FormField, string>>;
type ListError = 'request' | 'invalid' | null;

const EMPTY_FORM: CategoryForm = { name: '', slug: '', description: '', sortOrder: '0' };
const SLUG_PATTERN = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;
const NAME_MAX = 120;
const SLUG_MAX = 140;
const DESCRIPTION_MAX = 2000;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function isCategory(value: unknown): value is Category {
  return (
    isRecord(value) &&
    typeof value.id === 'string' &&
    typeof value.name === 'string' &&
    typeof value.slug === 'string' &&
    (value.description === null || typeof value.description === 'string') &&
    typeof value.active === 'boolean' &&
    typeof value.sort_order === 'number' &&
    Number.isInteger(value.sort_order) &&
    value.sort_order >= 0 &&
    typeof value.created_at === 'string' &&
    typeof value.updated_at === 'string'
  );
}

function validateForm(
  form: CategoryForm,
  t: (key: TranslationKey) => string,
): FieldErrors {
  const errors: FieldErrors = {};
  const name = form.name.trim();
  const slug = form.slug.trim();
  const sortOrder = form.sortOrder.trim();
  const description = form.description.trim();

  if (name.length < 1 || name.length > NAME_MAX) {
    errors.name = t('categories.nameRequired');
  }
  if (slug.length < 1 || slug.length > SLUG_MAX || !SLUG_PATTERN.test(slug)) {
    errors.slug = t('categories.slugInvalid');
  }
  if (!/^\d+$/.test(sortOrder) || !Number.isInteger(Number(sortOrder)) || Number(sortOrder) < 0) {
    errors.sortOrder = t('categories.sortInvalid');
  }
  if (description.length > DESCRIPTION_MAX) {
    errors.description = t('categories.validationFailed');
  }

  return errors;
}

function ListSkeleton() {
  return (
    <div className="space-y-3" aria-hidden="true">
      {Array.from({ length: 3 }).map((_, index) => (
        <div key={index} className="card-surface animate-pulse p-5">
          <div className="h-4 w-44 rounded bg-brand-soft" />
          <div className="mt-3 h-3 w-64 max-w-full rounded bg-brand-soft" />
        </div>
      ))}
    </div>
  );
}

export function CategoriesPage() {
  const { request } = useAuth();
  const { t } = useLocale();

  const [categories, setCategories] = useState<Category[]>([]);
  const [loading, setLoading] = useState(true);
  const [listError, setListError] = useState<ListError>(null);
  const [listVersion, setListVersion] = useState(0);
  const requestSeqRef = useRef(0);

  const [form, setForm] = useState<CategoryForm>(EMPTY_FORM);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [busy, setBusy] = useState(false);
  const [success, setSuccess] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const formRef = useRef<HTMLFormElement | null>(null);

  const fetchCategories = useCallback(async () => {
    const seq = ++requestSeqRef.current;
    setLoading(true);
    setListError(null);

    try {
      const response = await request<unknown>('/admin/categories');
      if (seq !== requestSeqRef.current) return;

      const data: unknown = response.data;
      if (!isRecord(data) || !Array.isArray(data.categories) || !data.categories.every(isCategory)) {
        setCategories([]);
        setListError('invalid');
        return;
      }
      setCategories(data.categories as Category[]);
    } catch {
      if (seq !== requestSeqRef.current) return;
      setCategories([]);
      setListError('request');
    } finally {
      if (seq === requestSeqRef.current) setLoading(false);
    }
  }, [request]);

  useEffect(() => {
    void fetchCategories();
  }, [fetchCategories, listVersion]);

  const updateField = (field: FormField, value: string) => {
    setForm((current) => ({ ...current, [field]: value }));
    setFieldErrors((current) => {
      if (!current[field]) return current;
      const next = { ...current };
      delete next[field];
      return next;
    });
    setActionError(null);
    setSuccess(null);
  };

  const resetForm = () => {
    setForm(EMPTY_FORM);
    setEditingId(null);
    setFieldErrors({});
    setActionError(null);
    setSuccess(null);
  };

  const startEdit = (category: Category) => {
    if (busy) return;
    setEditingId(category.id);
    setForm({
      name: category.name,
      slug: category.slug,
      description: category.description ?? '',
      sortOrder: String(category.sort_order),
    });
    setFieldErrors({});
    setActionError(null);
    setSuccess(null);
    formRef.current?.querySelector<HTMLInputElement>('#categories-name')?.focus();
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (busy) return;

    const errors = validateForm(form, t);
    if (Object.keys(errors).length > 0) {
      setFieldErrors(errors);
      setSuccess(null);
      setActionError(t('categories.validationFailed'));
      return;
    }

    setFieldErrors({});
    setBusy(true);
    setActionError(null);
    setSuccess(null);

    const name = form.name.trim();
    const slug = form.slug.trim();
    const description = form.description.trim();
    const sortOrder = Number(form.sortOrder.trim());
    const editing = editingId;
    const payload = editing
      ? { name, slug, description: description || null, sort_order: sortOrder }
      : { name, slug, ...(description ? { description } : {}), sort_order: sortOrder };

    try {
      const response = editing
        ? await request<unknown>(`/admin/categories/${encodeURIComponent(editing)}`, {
            method: 'PATCH',
            body: payload,
          })
        : await request<unknown>('/admin/categories', { method: 'POST', body: payload });

      const data: unknown = response.data;
      if (!isRecord(data) || !isCategory(data.category)) {
        setActionError(t('categories.actionFailed'));
        return;
      }

      resetForm();
      setSuccess(t(editing ? 'categories.updateSuccess' : 'categories.createSuccess'));
      setListVersion((version) => version + 1);
    } catch {
      setActionError(t('categories.actionFailed'));
    } finally {
      setBusy(false);
    }
  };

  const handleDeactivate = async (category: Category) => {
    if (busy || !category.active) return;
    if (!window.confirm(t('categories.deactivateConfirm'))) return;

    setBusy(true);
    setActionError(null);
    setSuccess(null);

    try {
      const response = await request<unknown>(
        `/admin/categories/${encodeURIComponent(category.id)}`,
        { method: 'DELETE' },
      );
      const data: unknown = response.data;
      if (!isRecord(data) || !isCategory(data.category)) {
        setActionError(t('categories.actionFailed'));
        return;
      }

      if (editingId === category.id) resetForm();
      setSuccess(t('categories.deactivateSuccess'));
      setListVersion((version) => version + 1);
    } catch {
      setActionError(t('categories.actionFailed'));
    } finally {
      setBusy(false);
    }
  };

  const liveMessage = success ?? (busy ? t('categories.saving') : loading ? t('categories.loading') : '');

  return (
    <section aria-labelledby="categories-heading" className="space-y-6">
      <div>
        <p className="text-xs font-semibold uppercase tracking-[0.2em] text-brand-brown">
          {t('app.admin')}
        </p>
        <h2 id="categories-heading" className="mt-2 text-2xl font-semibold text-brand-espresso">
          {t('nav.categories')}
        </h2>
        <p className="mt-2 text-sm leading-6 text-brand-brown">{t('categories.subtitle')}</p>
      </div>

      <p role="status" aria-live="polite" className="min-h-5 text-sm text-brand-brown">
        {liveMessage}
      </p>

      {loading ? <ListSkeleton /> : null}

      {!loading && listError ? (
        <div className="card-surface p-6" role="alert">
          <h3 className="text-lg font-semibold text-brand-espresso">{t('categories.errorTitle')}</h3>
          <p className="mt-2 text-sm leading-6 text-brand-brown">
            {listError === 'invalid' ? t('categories.invalidResponse') : t('categories.errorBody')}
          </p>
          <button
            type="button"
            onClick={() => void fetchCategories()}
            disabled={busy}
            className="mt-4 inline-flex rounded-full bg-brand-yellow px-4 py-2 text-sm font-semibold text-brand-espresso transition hover:bg-brand-yellow-dark disabled:cursor-not-allowed disabled:opacity-60"
          >
            {t('categories.retry')}
          </button>
        </div>
      ) : null}

      {!loading && !listError && categories.length === 0 ? (
        <div className="card-surface p-6">
          <h3 className="text-lg font-semibold text-brand-espresso">{t('categories.emptyTitle')}</h3>
          <p className="mt-2 text-sm leading-6 text-brand-brown">{t('categories.emptyBody')}</p>
        </div>
      ) : null}

      {!loading && !listError && categories.length > 0 ? (
        <ul className="space-y-3" aria-label={t('nav.categories')}>
          {categories.map((category) => (
            <li key={category.id} className="card-surface p-5">
              <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-3">
                    <h3 className="text-base font-semibold text-brand-espresso">{category.name}</h3>
                    <span className="rounded-full bg-brand-cream px-3 py-1 text-xs font-semibold text-brand-brown">
                      {t(category.active ? 'categories.active' : 'categories.inactive')}
                    </span>
                  </div>
                  <p className="mt-1 break-words text-sm text-brand-brown">{category.slug}</p>
                  {category.description ? (
                    <p className="mt-2 text-sm leading-6 text-brand-espresso">{category.description}</p>
                  ) : null}
                  <p className="mt-2 text-xs text-brand-brown">
                    {t('categories.sortOrder')}: {category.sort_order}
                  </p>
                </div>
                <div className="flex shrink-0 flex-wrap gap-3">
                  <button
                    type="button"
                    onClick={() => startEdit(category)}
                    disabled={busy}
                    aria-label={`${t('categories.edit')}: ${category.name}`}
                    className="inline-flex rounded-full border border-brand-border bg-brand-white px-4 py-2 text-sm font-semibold text-brand-espresso transition hover:bg-brand-soft disabled:cursor-not-allowed disabled:opacity-60"
                  >
                    {t('categories.edit')}
                  </button>
                  <button
                    type="button"
                    onClick={() => void handleDeactivate(category)}
                    disabled={busy || !category.active}
                    aria-label={`${t('categories.deactivate')}: ${category.name}`}
                    className="inline-flex rounded-full border border-brand-border bg-brand-white px-4 py-2 text-sm font-semibold text-brand-brown transition hover:bg-brand-cream disabled:cursor-not-allowed disabled:opacity-60"
                  >
                    {t('categories.deactivate')}
                  </button>
                </div>
              </div>
            </li>
          ))}
        </ul>
      ) : null}

      <form
        ref={formRef}
        onSubmit={(event) => void handleSubmit(event)}
        noValidate
        className="card-surface space-y-5 p-6"
      >
        <h3 className="text-lg font-semibold text-brand-espresso">
          {t(editingId ? 'categories.edit' : 'categories.create')}
        </h3>

        {actionError ? (
          <div className="rounded-2xl border border-brand-border bg-brand-cream p-4" role="alert">
            <p className="text-sm leading-6 text-brand-espresso">{actionError}</p>
          </div>
        ) : null}

        <div className="space-y-2">
          <label htmlFor="categories-name" className="block text-sm font-medium text-brand-espresso">
            {t('categories.name')}
          </label>
          <input
            id="categories-name"
            name="name"
            type="text"
            value={form.name}
            onChange={(event) => updateField('name', event.target.value)}
            disabled={busy}
            required
            maxLength={NAME_MAX}
            aria-required
            aria-invalid={Boolean(fieldErrors.name)}
            aria-describedby={fieldErrors.name ? 'categories-name-error' : undefined}
            className="w-full rounded-2xl border border-brand-border bg-brand-white px-4 py-3 text-sm text-brand-espresso disabled:cursor-not-allowed disabled:opacity-60"
          />
          {fieldErrors.name ? (
            <p id="categories-name-error" className="text-sm font-medium text-brand-espresso">
              {fieldErrors.name}
            </p>
          ) : null}
        </div>

        <div className="space-y-2">
          <label htmlFor="categories-slug" className="block text-sm font-medium text-brand-espresso">
            {t('categories.slug')}
          </label>
          <input
            id="categories-slug"
            name="slug"
            type="text"
            value={form.slug}
            onChange={(event) => updateField('slug', event.target.value)}
            disabled={busy}
            required
            maxLength={SLUG_MAX}
            aria-required
            aria-invalid={Boolean(fieldErrors.slug)}
            aria-describedby={fieldErrors.slug ? 'categories-slug-error' : undefined}
            className="w-full rounded-2xl border border-brand-border bg-brand-white px-4 py-3 text-sm text-brand-espresso disabled:cursor-not-allowed disabled:opacity-60"
          />
          {fieldErrors.slug ? (
            <p id="categories-slug-error" className="text-sm font-medium text-brand-espresso">
              {fieldErrors.slug}
            </p>
          ) : null}
        </div>

        <div className="space-y-2">
          <label htmlFor="categories-description" className="block text-sm font-medium text-brand-espresso">
            {t('categories.description')}
          </label>
          <textarea
            id="categories-description"
            name="description"
            rows={3}
            value={form.description}
            onChange={(event) => updateField('description', event.target.value)}
            disabled={busy}
            maxLength={DESCRIPTION_MAX}
            aria-invalid={Boolean(fieldErrors.description)}
            aria-describedby={fieldErrors.description ? 'categories-description-error' : undefined}
            className="w-full rounded-2xl border border-brand-border bg-brand-white px-4 py-3 text-sm text-brand-espresso disabled:cursor-not-allowed disabled:opacity-60"
          />
          {fieldErrors.description ? (
            <p id="categories-description-error" className="text-sm font-medium text-brand-espresso">
              {fieldErrors.description}
            </p>
          ) : null}
        </div>

        <div className="space-y-2">
          <label htmlFor="categories-sort-order" className="block text-sm font-medium text-brand-espresso">
            {t('categories.sortOrder')}
          </label>
          <input
            id="categories-sort-order"
            name="sort_order"
            type="number"
            min={0}
            step={1}
            value={form.sortOrder}
            onChange={(event) => updateField('sortOrder', event.target.value)}
            disabled={busy}
            required
            aria-required
            aria-invalid={Boolean(fieldErrors.sortOrder)}
            aria-describedby={fieldErrors.sortOrder ? 'categories-sort-order-error' : undefined}
            className="w-full rounded-2xl border border-brand-border bg-brand-white px-4 py-3 text-sm text-brand-espresso disabled:cursor-not-allowed disabled:opacity-60"
          />
          {fieldErrors.sortOrder ? (
            <p id="categories-sort-order-error" className="text-sm font-medium text-brand-espresso">
              {fieldErrors.sortOrder}
            </p>
          ) : null}
        </div>

        <div className="flex flex-wrap gap-3">
          <button
            type="submit"
            disabled={busy}
            className="inline-flex rounded-full bg-brand-yellow px-5 py-2.5 text-sm font-semibold text-brand-espresso transition hover:bg-brand-yellow-dark disabled:cursor-not-allowed disabled:opacity-50"
          >
            {t('categories.save')}
          </button>
          <button
            type="button"
            onClick={resetForm}
            disabled={busy}
            className="inline-flex rounded-full border border-brand-border bg-brand-white px-5 py-2.5 text-sm font-semibold text-brand-espresso transition hover:bg-brand-soft disabled:cursor-not-allowed disabled:opacity-50"
          >
            {t('categories.cancel')}
          </button>
        </div>
      </form>
    </section>
  );
}
