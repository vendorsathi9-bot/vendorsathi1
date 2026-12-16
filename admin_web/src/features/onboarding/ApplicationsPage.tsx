import { useCallback, useEffect, useRef, useState } from 'react';

import { useAuth } from '../../core/auth/AuthProvider';
import { cn } from '../../lib/cn';
import { AgentOperations } from './AgentOperations';
import { useLocale } from '../../localization/LocaleProvider';
import type { TranslationKey } from '../../localization/translations';

export type ApplicationKind = 'vendors' | 'agents';

type ApplicationStatus = 'pending_review' | 'approved' | 'rejected' | 'suspended';
type ActionName = 'approve' | 'reject' | 'suspend' | 'reactivate';
type ErrorKind = 'request' | 'invalid' | null;

interface VendorApplication {
  id: string;
  owner_user_id: string;
  business_name: string;
  owner_name: string;
  phone: string;
  email: string;
  business_address: string;
  latitude: number | null;
  longitude: number | null;
  approval_status: string;
  created_at: string;
  updated_at: string;
}

interface AgentApplication {
  id: string;
  user_id: string;
  name: string;
  phone: string;
  address: string;
  licence_number: string;
  licence_document_key: string;
  approval_status: string;
  created_at: string;
  updated_at: string;
}

interface VendorApplicationDetail extends VendorApplication {
  approved_by: string | null;
  approved_at: string | null;
  rejected_at: string | null;
  rejection_reason: string | null;
  suspended_at: string | null;
  online_status: string;
  delivery_enabled: boolean;
  pickup_enabled: boolean;
}

interface AgentApplicationDetail extends AgentApplication {
  approved_by: string | null;
  approved_at: string | null;
  rejected_at: string | null;
  rejection_reason: string | null;
  suspended_at: string | null;
  availability_status: string;
  active_delivery_count: number;
  licence_download_available: boolean;
}

type Application = VendorApplication | AgentApplication;
type ApplicationDetail = VendorApplicationDetail | AgentApplicationDetail;

const STATUS_OPTIONS: ApplicationStatus[] = ['pending_review', 'approved', 'rejected', 'suspended'];
const PAGE_LIMIT = 20;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function isNullableString(value: unknown): boolean {
  return value === null || typeof value === 'string';
}

function isVendorApplication(value: unknown): value is VendorApplication {
  if (!isRecord(value)) return false;
  return (
    typeof value.id === 'string' &&
    typeof value.owner_user_id === 'string' &&
    typeof value.business_name === 'string' &&
    typeof value.owner_name === 'string' &&
    typeof value.phone === 'string' &&
    typeof value.email === 'string' &&
    typeof value.business_address === 'string' &&
    (value.latitude === null || typeof value.latitude === 'number') &&
    (value.longitude === null || typeof value.longitude === 'number') &&
    typeof value.approval_status === 'string' &&
    typeof value.created_at === 'string' &&
    typeof value.updated_at === 'string'
  );
}

function isAgentApplication(value: unknown): value is AgentApplication {
  if (!isRecord(value)) return false;
  return (
    typeof value.id === 'string' &&
    typeof value.user_id === 'string' &&
    typeof value.name === 'string' &&
    typeof value.phone === 'string' &&
    typeof value.address === 'string' &&
    typeof value.licence_number === 'string' &&
    typeof value.licence_document_key === 'string' &&
    typeof value.approval_status === 'string' &&
    typeof value.created_at === 'string' &&
    typeof value.updated_at === 'string'
  );
}

function isApplication(value: unknown, kind: ApplicationKind): value is Application {
  return kind === 'vendors' ? isVendorApplication(value) : isAgentApplication(value);
}

function hasCommonDetailFields(value: Record<string, unknown>): boolean {
  return (
    isNullableString(value.approved_by) &&
    isNullableString(value.approved_at) &&
    isNullableString(value.rejected_at) &&
    isNullableString(value.rejection_reason) &&
    isNullableString(value.suspended_at)
  );
}

function isVendorDetail(value: unknown): value is VendorApplicationDetail {
  return (
    isVendorApplication(value) &&
    isRecord(value) &&
    hasCommonDetailFields(value) &&
    typeof value.online_status === 'string' &&
    typeof value.delivery_enabled === 'boolean' &&
    typeof value.pickup_enabled === 'boolean'
  );
}

function isAgentDetail(value: unknown): value is AgentApplicationDetail {
  return (
    isAgentApplication(value) &&
    isRecord(value) &&
    hasCommonDetailFields(value) &&
    typeof value.availability_status === 'string' &&
    typeof value.active_delivery_count === 'number' &&
    typeof value.licence_download_available === 'boolean'
  );
}

function isDetail(value: unknown, kind: ApplicationKind): value is ApplicationDetail {
  return kind === 'vendors' ? isVendorDetail(value) : isAgentDetail(value);
}

function isDetailEnvelope(value: unknown, kind: ApplicationKind): value is { application: ApplicationDetail } {
  return isRecord(value) && isDetail(value.application, kind);
}

function nextCursorFrom(value: unknown): string | null {
  if (!isRecord(value) || !isRecord(value.meta) || !isRecord(value.meta.pagination)) return null;
  const pagination = value.meta.pagination;
  return pagination.has_more === true && typeof pagination.next_cursor === 'string'
    ? pagination.next_cursor
    : null;
}

function statusLabel(status: string, t: (key: TranslationKey) => string): string {
  return STATUS_OPTIONS.includes(status as ApplicationStatus)
    ? t(`onboarding.status.${status}` as TranslationKey)
    : t('onboarding.status.unknown');
}

function listTitle(item: Application, kind: ApplicationKind): string {
  return kind === 'vendors' && isVendorApplication(item)
    ? item.business_name
    : kind === 'agents' && isAgentApplication(item)
      ? item.name
      : item.id;
}

function listSubtitle(item: Application, kind: ApplicationKind): string {
  return kind === 'vendors' && isVendorApplication(item)
    ? item.owner_name
    : kind === 'agents' && isAgentApplication(item)
      ? item.licence_number
      : item.phone;
}

interface DetailRow {
  label: string;
  value: string;
}

function detailRows(
  detail: ApplicationDetail,
  kind: ApplicationKind,
  t: (key: TranslationKey) => string,
): DetailRow[] {
  const missing = t('onboarding.value.notProvided');
  const optional = (value: string | null) => value ?? missing;
  const boolean = (value: boolean) => t(value ? 'onboarding.value.yes' : 'onboarding.value.no');

  const common: DetailRow[] = [
    { label: t('onboarding.field.id'), value: detail.id },
    { label: t('onboarding.field.status'), value: statusLabel(detail.approval_status, t) },
    { label: t('onboarding.field.approvedBy'), value: optional(detail.approved_by) },
    { label: t('onboarding.field.approvedAt'), value: optional(detail.approved_at) },
    { label: t('onboarding.field.rejectedAt'), value: optional(detail.rejected_at) },
    { label: t('onboarding.field.rejectionReason'), value: optional(detail.rejection_reason) },
    { label: t('onboarding.field.suspendedAt'), value: optional(detail.suspended_at) },
    { label: t('onboarding.field.createdAt'), value: detail.created_at },
    { label: t('onboarding.field.updatedAt'), value: detail.updated_at },
  ];

  if (kind === 'vendors' && isVendorDetail(detail)) {
    const coordinates =
      detail.latitude === null || detail.longitude === null
        ? missing
        : `${detail.latitude}, ${detail.longitude}`;
    return [
      ...common,
      { label: t('onboarding.field.businessName'), value: detail.business_name },
      { label: t('onboarding.field.ownerName'), value: detail.owner_name },
      { label: t('onboarding.field.ownerUserId'), value: detail.owner_user_id },
      { label: t('onboarding.field.phone'), value: detail.phone },
      { label: t('onboarding.field.email'), value: detail.email },
      { label: t('onboarding.field.address'), value: detail.business_address },
      { label: t('onboarding.field.coordinates'), value: coordinates },
      { label: t('onboarding.field.operationalStatus'), value: detail.online_status },
      { label: t('onboarding.field.deliveryEnabled'), value: boolean(detail.delivery_enabled) },
      { label: t('onboarding.field.pickupEnabled'), value: boolean(detail.pickup_enabled) },
    ];
  }

  if (kind === 'agents' && isAgentDetail(detail)) {
    return [
      ...common,
      { label: t('onboarding.field.ownerName'), value: detail.name },
      { label: t('onboarding.field.userId'), value: detail.user_id },
      { label: t('onboarding.field.phone'), value: detail.phone },
      { label: t('onboarding.field.address'), value: detail.address },
      { label: t('onboarding.field.licenceNumber'), value: detail.licence_number },
      { label: t('onboarding.field.licenceDocument'), value: detail.licence_document_key },
      { label: t('onboarding.field.operationalStatus'), value: detail.availability_status },
      { label: t('onboarding.field.activeDeliveries'), value: String(detail.active_delivery_count) },
      {
        label: t('onboarding.field.licenceDocument'),
        value: t(
          detail.licence_download_available
            ? 'onboarding.value.licenceAvailable'
            : 'onboarding.value.licenceUnavailable',
        ),
      },
    ];
  }

  return common;
}

function ListSkeleton() {
  return (
    <div className="space-y-3" aria-hidden="true">
      {Array.from({ length: 4 }).map((_, index) => (
        <div key={index} className="card-surface animate-pulse p-4">
          <div className="h-4 w-40 rounded bg-brand-soft" />
          <div className="mt-3 h-3 w-64 max-w-full rounded bg-brand-soft" />
        </div>
      ))}
    </div>
  );
}

function DetailSkeleton() {
  return (
    <div className="mt-5 space-y-3" aria-hidden="true">
      {Array.from({ length: 6 }).map((_, index) => (
        <div key={index} className="animate-pulse">
          <div className="h-3 w-28 rounded bg-brand-soft" />
          <div className="mt-2 h-4 w-2/3 rounded bg-brand-soft" />
        </div>
      ))}
    </div>
  );
}

export function ApplicationsPage({ kind }: { kind: ApplicationKind }) {
  const { request } = useAuth();
  const { t } = useLocale();

  const [status, setStatus] = useState<ApplicationStatus>('pending_review');
  const [searchDraft, setSearchDraft] = useState('');
  const [search, setSearch] = useState('');
  const [items, setItems] = useState<Application[]>([]);
  const [cursor, setCursor] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [listError, setListError] = useState<ErrorKind>(null);
  const [listVersion, setListVersion] = useState(0);
  const requestSeqRef = useRef(0);

  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [detail, setDetail] = useState<ApplicationDetail | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState<ErrorKind>(null);
  const [detailVersion, setDetailVersion] = useState(0);

  const [reason, setReason] = useState('');
  const [reasonError, setReasonError] = useState<string | null>(null);
  const [actionBusy, setActionBusy] = useState<ActionName | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [actionSuccess, setActionSuccess] = useState<string | null>(null);

  const fetchPage = useCallback(
    async (cursorValue: string | null, append: boolean) => {
      const seq = ++requestSeqRef.current;
      if (append) setLoadingMore(true);
      else setLoading(true);
      setListError(null);

      const params = new URLSearchParams({ status, limit: String(PAGE_LIMIT) });
      if (search) params.set('q', search);
      if (cursorValue) params.set('cursor', cursorValue);

      try {
        const response = await request<unknown>(`/admin/${kind}?${params.toString()}`);
        if (seq !== requestSeqRef.current) return;
        const payloadItems: unknown = response.data;
        if (!Array.isArray(payloadItems) || !payloadItems.every((item) => isApplication(item, kind))) {
          setItems([]);
          setCursor(null);
          setListError('invalid');
          return;
        }
        const applications = payloadItems as Application[];
        setItems((current) => (append ? [...current, ...applications] : applications));
        setCursor(nextCursorFrom(response));
      } catch {
        if (seq !== requestSeqRef.current) return;
        if (!append) setItems([]);
        setCursor(null);
        setListError('request');
      } finally {
        if (seq === requestSeqRef.current) {
          setLoading(false);
          setLoadingMore(false);
        }
      }
    },
    [kind, request, status, search],
  );

  useEffect(() => {
    setSelectedId(null);
    setDetail(null);
    setReason('');
    setReasonError(null);
    setActionError(null);
    setActionSuccess(null);
  }, [kind, status, search]);

  useEffect(() => {
    void fetchPage(null, false);
  }, [fetchPage, listVersion]);

  useEffect(() => {
    if (!selectedId) {
      setDetail(null);
      setDetailError(null);
      setDetailLoading(false);
      return;
    }

    let active = true;
    setDetail(null);
    setDetailError(null);
    setDetailLoading(true);

    void request<unknown>(`/admin/${kind}/${encodeURIComponent(selectedId)}`)
      .then((response) => {
        if (!active) return;
        if (!isDetailEnvelope(response.data, kind)) setDetailError('invalid');
        else setDetail(response.data.application);
      })
      .catch(() => {
        if (active) setDetailError('request');
      })
      .finally(() => {
        if (active) setDetailLoading(false);
      });

    return () => {
      active = false;
    };
  }, [kind, request, selectedId, detailVersion]);

  const handleSelect = (id: string) => {
    if (id === selectedId) return;
    setSelectedId(id);
    setReason('');
    setReasonError(null);
    setActionError(null);
    setActionSuccess(null);
  };

  const runAction = async (action: ActionName) => {
    if (!detail || actionBusy) return;
    const trimmedReason = reason.trim();
    if (action === 'reject' && !trimmedReason) {
      setReasonError(t('onboarding.reason.required'));
      return;
    }

    setActionBusy(action);
    setActionError(null);
    setActionSuccess(null);
    setReasonError(null);

    const body: { reason: string } | undefined =
      action === 'reject' || (action === 'suspend' && trimmedReason) ? { reason: trimmedReason } : undefined;

    try {
      await request<unknown>(`/admin/${kind}/${encodeURIComponent(detail.id)}/${action}`, {
        method: 'POST',
        ...(body ? { body } : {}),
      });
      setActionSuccess(t('onboarding.actionSuccess'));
      setReason('');
      setDetailVersion((version) => version + 1);
      setListVersion((version) => version + 1);
    } catch {
      // A conflict or missing storage must never be reported as a successful status change.
      setActionSuccess(null);
      setActionError(t('onboarding.actionFailed'));
    } finally {
      setActionBusy(null);
    }
  };

  const canReview = detail?.approval_status === 'pending_review';
  const canSuspend = detail?.approval_status === 'approved';
  const canReactivate = detail?.approval_status === 'suspended';
  const busy = actionBusy !== null;
  const liveMessage = actionSuccess ?? (busy ? t('onboarding.actions.working') : '');

  return (
    <section aria-labelledby="onboarding-heading" className="space-y-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.2em] text-brand-brown">
            {t('app.admin')}
          </p>
          <h2 id="onboarding-heading" className="mt-2 text-2xl font-semibold text-brand-espresso">
            {t(kind === 'vendors' ? 'nav.vendors' : 'nav.agents')}
          </h2>
          <p className="mt-2 text-sm leading-6 text-brand-brown">
            {t(kind === 'vendors' ? 'onboarding.vendors.subtitle' : 'onboarding.agents.subtitle')}
          </p>
        </div>

        <form className="flex flex-wrap items-end gap-2" onSubmit={(event) => { event.preventDefault(); setSearch(searchDraft.trim()); }}><label className="text-sm font-medium text-brand-espresso">{t('onboarding.search')}<input className="mt-1 block rounded-full border border-brand-border bg-brand-white px-4 py-2" maxLength={100} value={searchDraft} onChange={event => setSearchDraft(event.target.value)} /></label><button className="rounded-full bg-brand-espresso px-4 py-2 text-sm text-white" type="submit">{t('onboarding.searchAction')}</button></form>
        <div className="flex flex-col gap-2">
          <label htmlFor="onboarding-status-filter" className="text-sm font-medium text-brand-espresso">
            {t('onboarding.filter.label')}
          </label>
          <select
            id="onboarding-status-filter"
            value={status}
            onChange={(event) => setStatus(event.target.value as ApplicationStatus)}
            className="rounded-full border border-brand-border bg-brand-white px-4 py-2 text-sm text-brand-espresso"
          >
            {STATUS_OPTIONS.map((value) => (
              <option key={value} value={value}>
                {t(`onboarding.status.${value}` as TranslationKey)}
              </option>
            ))}
          </select>
        </div>
      </div>

      <p role="status" aria-live="polite" className="min-h-5 text-sm text-brand-brown">
        {liveMessage || (loading ? t('onboarding.loading') : loadingMore ? t('onboarding.loadingMore') : '')}
      </p>

      {loading ? <ListSkeleton /> : null}

      {!loading && listError ? (
        <div className="card-surface p-6" role="alert">
          <h3 className="text-lg font-semibold text-brand-espresso">{t('onboarding.errorTitle')}</h3>
          <p className="mt-2 text-sm leading-6 text-brand-brown">
            {listError === 'invalid' ? t('onboarding.invalidResponse') : t('onboarding.errorBody')}
          </p>
          <button
            type="button"
            onClick={() => void fetchPage(null, false)}
            className="mt-4 inline-flex rounded-full bg-brand-yellow px-4 py-2 text-sm font-semibold text-brand-espresso hover:bg-brand-yellow-dark"
          >
            {t('onboarding.retry')}
          </button>
        </div>
      ) : null}

      {!loading && !listError && items.length === 0 ? (
        <div className="card-surface p-6">
          <h3 className="text-lg font-semibold text-brand-espresso">{t('onboarding.emptyTitle')}</h3>
          <p className="mt-2 text-sm leading-6 text-brand-brown">{t('onboarding.emptyBody')}</p>
        </div>
      ) : null}

      {!loading && !listError && items.length > 0 ? (
        <ul className="space-y-3" aria-label={t(kind === 'vendors' ? 'nav.vendors' : 'nav.agents')}>
          {items.map((item) => (
            <li key={item.id}>
              <button
                type="button"
                onClick={() => handleSelect(item.id)}
                aria-pressed={selectedId === item.id}
                className={cn(
                  'flex w-full flex-col items-start gap-2 rounded-3xl border p-4 text-left transition sm:flex-row sm:items-center sm:justify-between',
                  selectedId === item.id
                    ? 'border-brand-yellow bg-brand-soft shadow-card'
                    : 'border-brand-border bg-brand-white hover:border-brand-yellow hover:bg-brand-cream',
                )}
              >
                <span className="min-w-0">
                  <span className="block truncate text-base font-semibold text-brand-espresso">
                    {listTitle(item, kind)}
                  </span>
                  <span className="mt-1 block text-sm text-brand-brown">{listSubtitle(item, kind)}</span>
                </span>
                <span className="rounded-full bg-brand-cream px-3 py-1 text-xs font-semibold text-brand-brown">
                  {statusLabel(item.approval_status, t)}
                </span>
              </button>
            </li>
          ))}
          {cursor ? (
            <li className="pt-2">
              <button
                type="button"
                onClick={() => void fetchPage(cursor, true)}
                disabled={loadingMore || busy}
                className="inline-flex rounded-full border border-brand-border bg-brand-white px-4 py-2 text-sm font-semibold text-brand-espresso transition hover:bg-brand-soft disabled:cursor-not-allowed disabled:opacity-60"
              >
                {t('onboarding.loadMore')}
              </button>
            </li>
          ) : null}
        </ul>
      ) : null}

      <div className="card-surface p-6">
        <h3 className="text-lg font-semibold text-brand-espresso">{t('onboarding.detail.heading')}</h3>

        {!selectedId ? <p className="mt-3 text-sm leading-6 text-brand-brown">{t('onboarding.detail.placeholder')}</p> : null}

        {selectedId && detailLoading ? <DetailSkeleton /> : null}

        {selectedId && !detailLoading && detailError ? (
          <div className="mt-4 rounded-2xl border border-brand-border bg-brand-cream p-5" role="alert">
            <h4 className="font-semibold text-brand-espresso">{t('onboarding.detail.errorTitle')}</h4>
            <p className="mt-2 text-sm leading-6 text-brand-brown">
              {detailError === 'invalid' ? t('onboarding.invalidResponse') : t('onboarding.detail.errorBody')}
            </p>
            <button
              type="button"
              onClick={() => setDetailVersion((version) => version + 1)}
              className="mt-4 inline-flex rounded-full bg-brand-yellow px-4 py-2 text-sm font-semibold text-brand-espresso hover:bg-brand-yellow-dark"
            >
              {t('onboarding.detail.retry')}
            </button>
          </div>
        ) : null}

        {detail ? (
          <>
            <dl className="mt-5 grid gap-x-8 gap-y-4 sm:grid-cols-2">
              {detailRows(detail, kind, t).map((row) => (
                <div key={`${row.label}-${row.value}`} className="border-b border-brand-border/70 pb-3">
                  <dt className="text-xs font-semibold uppercase tracking-wider text-brand-brown">{row.label}</dt>
                  <dd className="mt-1 break-words text-sm text-brand-espresso">{row.value}</dd>
                </div>
              ))}
            </dl>

            {kind === 'agents' && isAgentDetail(detail) && detail.approval_status === 'approved' ? <AgentOperations id={detail.id} /> : null}

            {(canReview || canSuspend) ? (
              <div className="mt-6 max-w-xl space-y-2">
                <label htmlFor="onboarding-reason" className="block text-sm font-medium text-brand-espresso">
                  {t(canReview ? 'onboarding.reason.label' : 'onboarding.suspendReason.label')}
                </label>
                <textarea
                  id="onboarding-reason"
                  rows={3}
                  value={reason}
                  onChange={(event) => {
                    setReason(event.target.value);
                    if (reasonError) setReasonError(null);
                  }}
                  aria-required={canReview}
                  aria-invalid={Boolean(reasonError)}
                  placeholder={t(canReview ? 'onboarding.reason.placeholder' : 'onboarding.suspendReason.placeholder')}
                  className="w-full rounded-2xl border border-brand-border bg-brand-white px-4 py-3 text-sm text-brand-espresso placeholder:text-brand-brown"
                />
                {reasonError ? <p className="text-sm font-medium text-brand-espresso">{reasonError}</p> : null}
              </div>
            ) : null}

            {actionError ? (
              <div className="mt-4 rounded-2xl border border-brand-border bg-brand-cream p-4" role="alert">
                <p className="text-sm leading-6 text-brand-espresso">{actionError}</p>
              </div>
            ) : null}

            <div className="mt-6 flex flex-wrap gap-3">
              <button
                type="button"
                onClick={() => void runAction('approve')}
                disabled={!canReview || busy}
                className="inline-flex rounded-full bg-brand-yellow px-5 py-2.5 text-sm font-semibold text-brand-espresso transition hover:bg-brand-yellow-dark disabled:cursor-not-allowed disabled:opacity-50"
              >
                {t('onboarding.actions.approve')}
              </button>
              <button
                type="button"
                onClick={() => void runAction('reject')}
                disabled={!canReview || busy || reason.trim().length === 0}
                className="inline-flex rounded-full border border-brand-border bg-brand-white px-5 py-2.5 text-sm font-semibold text-brand-espresso transition hover:bg-brand-soft disabled:cursor-not-allowed disabled:opacity-50"
              >
                {t('onboarding.actions.reject')}
              </button>
              <button
                type="button"
                onClick={() => void runAction('suspend')}
                disabled={!canSuspend || busy}
                className="inline-flex rounded-full border border-brand-border bg-brand-white px-5 py-2.5 text-sm font-semibold text-brand-espresso transition hover:bg-brand-soft disabled:cursor-not-allowed disabled:opacity-50"
              >
                {t('onboarding.actions.suspend')}
              </button>
              <button
                type="button"
                onClick={() => void runAction('reactivate')}
                disabled={!canReactivate || busy}
                className="inline-flex rounded-full border border-brand-border bg-brand-white px-5 py-2.5 text-sm font-semibold text-brand-espresso transition hover:bg-brand-soft disabled:cursor-not-allowed disabled:opacity-50"
              >
                {t('onboarding.actions.reactivate')}
              </button>
            </div>
          </>
        ) : null}
      </div>
    </section>
  );
}

export function VendorApplicationsPage() {
  return <ApplicationsPage kind="vendors" />;
}

export function AgentApplicationsPage() {
  return <ApplicationsPage kind="agents" />;
}
