import { useCallback, useEffect, useState } from 'react';

import { useAuth } from '../../core/auth/AuthProvider';
import { useLocale } from '../../localization/LocaleProvider';

const phaseCopy={
 en:{activity:'Platform activity',period:'Period',today:'Today',week:'This week',month:'This month',outstandingNote:'Outstanding Udhaar is the current balance.',orders:'Orders placed',completed:'Completed',cancelled:'Cancelled',failed:'Failed',sales:'Completed sales',commission:'Commission',udhaar:'Current Udhaar outstanding',earnings:'Agent earnings',cash:'Cash awaiting vendor confirmation'},
 kn:{activity:'ವೇದಿಕೆಯ ಚಟುವಟಿಕೆ',period:'ಅವಧಿ',today:'ಇಂದು',week:'ಈ ವಾರ',month:'ಈ ತಿಂಗಳು',outstandingNote:'ಉಳಿದ ಉಧಾರ್ ಪ್ರಸ್ತುತ ಬಾಕಿಯಾಗಿದೆ.',orders:'ಇಟ್ಟ ಆರ್ಡರ್‌ಗಳು',completed:'ಪೂರ್ಣಗೊಂಡವು',cancelled:'ರದ್ದಾದವು',failed:'ವಿಫಲವಾದವು',sales:'ಪೂರ್ಣಗೊಂಡ ಮಾರಾಟ',commission:'ಕಮಿಷನ್',udhaar:'ಪ್ರಸ್ತುತ ಉಧಾರ್ ಬಾಕಿ',earnings:'ಏಜೆಂಟ್ ಗಳಿಕೆ',cash:'ಮಾರಾಟಗಾರರ ದೃಢೀಕರಣಕ್ಕೆ ಕಾಯುತ್ತಿರುವ ನಗದು'},
 hi:{activity:'प्लेटफ़ॉर्म गतिविधि',period:'अवधि',today:'आज',week:'इस सप्ताह',month:'इस महीने',outstandingNote:'बकाया उधार वर्तमान शेष है।',orders:'दिए गए ऑर्डर',completed:'पूरे हुए',cancelled:'रद्द हुए',failed:'विफल हुए',sales:'पूरी हुई बिक्री',commission:'कमीशन',udhaar:'वर्तमान उधार बकाया',earnings:'एजेंट कमाई',cash:'विक्रेता पुष्टि की प्रतीक्षा में नकद'}
} as const;
interface PlatformSummary { from: string; to: string; timezone: string; orders: number; completed: number; cancelled: number; failed: number; gross_paise: number; commission_paise: number; udhaar_outstanding_paise: number; agent_earnings_paise: number; cash_recorded_paise: number; cash_confirmed_paise: number }
interface OverviewData {
  users_by_role: {
    customer: number;
    vendor: number;
    delivery_agent: number;
    super_admin: number;
  };
  total_users: number;
  active_sessions: number;
}

function isOverviewData(value: unknown): value is OverviewData {
  if (!value || typeof value !== 'object') return false;
  const record = value as Record<string, unknown>;
  const roles = record.users_by_role as Record<string, unknown> | undefined;
  return (
    typeof record.total_users === 'number' &&
    typeof record.active_sessions === 'number' &&
    !!roles &&
    typeof roles.customer === 'number' &&
    typeof roles.vendor === 'number' &&
    typeof roles.delivery_agent === 'number' &&
    typeof roles.super_admin === 'number'
  );
}

function StatCard({ label, value }: { label: string; value: string }) {
  return (
    <article className="card-surface p-5">
      <p className="text-sm font-medium text-brand-brown">{label}</p>
      <p className="mt-3 text-3xl font-semibold tracking-tight text-brand-espresso">{value}</p>
    </article>
  );
}

function OverviewSkeleton() {
  return (
    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3" aria-hidden="true">
      {Array.from({ length: 6 }).map((_, index) => (
        <div key={index} className="card-surface animate-pulse p-5">
          <div className="h-4 w-28 rounded bg-brand-soft" />
          <div className="mt-4 h-9 w-20 rounded bg-brand-soft" />
        </div>
      ))}
    </div>
  );
}

export function OverviewPage() {
  const { request } = useAuth();
  const { t, formatNumber, locale } = useLocale(); const c=phaseCopy[locale];
  const [data, setData] = useState<OverviewData | null>(null);
  const [platform, setPlatform] = useState<PlatformSummary | null>(null);
  const [period, setPeriod] = useState('daily');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const response = await request<unknown>('/admin/overview');
      try { const metrics = await request<{summary: PlatformSummary}>(`/admin/reports/overview?period=${period}`); setPlatform(metrics.data.summary); }
      catch { setPlatform(null); }
      if (!isOverviewData(response.data)) {
        setData(null);
        setError('invalid');
        return;
      }
      setData(response.data);
    } catch {
      setError('request');
      setData(null);
    } finally {
      setLoading(false);
    }
  }, [request, period]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <section aria-labelledby="overview-heading" className="space-y-6">
      <div>
        <p className="text-sm leading-6 text-brand-brown">{t('overview.subtitle')}</p>
      </div>

      {loading ? <OverviewSkeleton /> : null}

      {!loading && error ? (
        <div className="card-surface p-6" role="alert">
          <h2 className="text-lg font-semibold text-brand-espresso">{t('overview.errorTitle')}</h2>
          <p className="mt-2 text-sm leading-6 text-brand-brown">{t('overview.errorBody')}</p>
          <button
            type="button"
            onClick={() => void load()}
            className="mt-4 inline-flex rounded-full bg-brand-yellow px-4 py-2 text-sm font-semibold text-brand-espresso hover:bg-brand-yellow-dark"
          >
            {t('overview.retry')}
          </button>
        </div>
      ) : null}

      {!loading && !error && !data ? (
        <div className="card-surface p-6">
          <h2 className="text-lg font-semibold text-brand-espresso">{t('overview.emptyTitle')}</h2>
          <p className="mt-2 text-sm leading-6 text-brand-brown">{t('overview.emptyBody')}</p>
        </div>
      ) : null}

      {!loading && !error && platform && <section className="space-y-3"><div className="flex flex-wrap items-center justify-between gap-3"><h2 className="text-lg font-semibold">{c.activity}</h2><label className="text-sm">Period <select className="ml-2 rounded border border-brand-border p-2" value={period} onChange={event => setPeriod(event.target.value)}><option value="daily">{c.today}</option><option value="weekly">{c.week}</option><option value="monthly">{c.month}</option></select></label></div><p className="text-xs text-brand-brown">{new Date(platform.from).toLocaleDateString('en-IN', {timeZone:'Asia/Kolkata'})} – {new Date(platform.to).toLocaleDateString('en-IN', {timeZone:'Asia/Kolkata'})} · Asia/Kolkata. {c.outstandingNote}</p><div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3"><StatCard label={c.orders} value={formatNumber(platform.orders)} /><StatCard label={c.completed} value={formatNumber(platform.completed)} /><StatCard label={c.cancelled} value={formatNumber(platform.cancelled)} /><StatCard label={c.failed} value={formatNumber(platform.failed)} /><StatCard label={c.sales} value={`₹${(platform.gross_paise/100).toFixed(2)}`} /><StatCard label={c.commission} value={`₹${(platform.commission_paise/100).toFixed(2)}`} /><StatCard label={c.udhaar} value={`₹${(platform.udhaar_outstanding_paise/100).toFixed(2)}`} /><StatCard label={c.earnings} value={`₹${(platform.agent_earnings_paise/100).toFixed(2)}`} /><StatCard label={c.cash} value={`₹${(platform.cash_recorded_paise/100).toFixed(2)}`} /></div></section>}

      {!loading && !error && data ? (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3" aria-live="polite">
          <StatCard label={t('overview.totalUsers')} value={formatNumber(data.total_users)} />
          <StatCard label={t('overview.activeSessions')} value={formatNumber(data.active_sessions)} />
          <StatCard label={t('overview.customers')} value={formatNumber(data.users_by_role.customer)} />
          <StatCard label={t('overview.vendors')} value={formatNumber(data.users_by_role.vendor)} />
          <StatCard label={t('overview.agents')} value={formatNumber(data.users_by_role.delivery_agent)} />
          <StatCard label={t('overview.superAdmins')} value={formatNumber(data.users_by_role.super_admin)} />
        </div>
      ) : null}
    </section>
  );
}
