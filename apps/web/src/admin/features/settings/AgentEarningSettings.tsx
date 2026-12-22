import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { useAuth } from '../../core/auth/AuthProvider';
import { useLocale } from '../../localization/LocaleProvider';

export function AgentEarningSettings() {
  const { request } = useAuth();
  const { locale } = useLocale();
  const label = (en: string, hi: string, kn: string) => locale === 'hi' ? hi : locale === 'kn' ? kn : en;
  const [minimum, setMinimum] = useState('');
  const [perKm, setPerKm] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [saved, setSaved] = useState(false);
  const load = useCallback(async () => {
    try {
      const response = await request<{ rates: { minimum_pay_paise: number; per_km_rate_paise: number } | null }>('/admin/settings/agent-earnings');
      setMinimum(response.data.rates?.minimum_pay_paise.toString() ?? '');
      setPerKm(response.data.rates?.per_km_rate_paise.toString() ?? '');
      setError('');
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'Request failed'); }
  }, [request]);
  useEffect(() => { void load(); }, [load]);
  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const minimumPay = Number(minimum);
    const rate = Number(perKm);
    if (![minimumPay, rate].every((value) => Number.isSafeInteger(value) && value >= 0 && value <= 10000000)) {
      setError(label('Enter nonnegative paise values up to 10,000,000.','0 से 10,000,000 तक पैसों में मान दर्ज करें।','0 ರಿಂದ 10,000,000 ಪೈಸೆಯ ಮೌಲ್ಯಗಳನ್ನು ನಮೂದಿಸಿ.'));
      return;
    }
    setBusy(true); setSaved(false); setError('');
    try {
      await request('/admin/settings/agent-earnings', { method: 'PUT', body: { minimum_pay_paise: minimumPay, per_km_rate_paise: rate } });
      setSaved(true);
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'Request failed'); }
    finally { setBusy(false); }
  }
  return <form onSubmit={(event) => void save(event)} className="card-surface space-y-4 p-5">
    <h2 className="text-lg font-semibold text-brand-espresso">{label('Agent earnings rates','एजेंट कमाई दरें','ಏಜೆಂಟ್ ಗಳಿಕೆ ದರಗಳು')}</h2>
    <div className="flex flex-wrap gap-4">
      <label>{label('Minimum pay (paise)','न्यूनतम भुगतान (पैसे)','ಕನಿಷ್ಠ ವೇತನ (ಪೈಸೆ)')}<input className="mt-2 block w-40 rounded border p-2" type="number" min="0" max="10000000" required value={minimum} onChange={(event) => setMinimum(event.target.value)} /></label>
      <label>{label('Rate per road km (paise)','प्रति सड़क किमी दर (पैसे)','ಪ್ರತಿ ರಸ್ತೆ ಕಿಮೀ ದರ (ಪೈಸೆ)')}<input className="mt-2 block w-40 rounded border p-2" type="number" min="0" max="10000000" required value={perKm} onChange={(event) => setPerKm(event.target.value)} /></label>
    </div>
    <button disabled={busy} className="rounded bg-brand-espresso px-4 py-2 text-white disabled:opacity-50">{label('Save rates','दरें सहेजें','ದರಗಳನ್ನು ಉಳಿಸಿ')}</button>
    {error && <p role="alert" className="text-red-700">{error}</p>}
    {saved && <p role="status" className="text-green-700">{label('Rates saved','दरें सहेजी गईं','ದರಗಳನ್ನು ಉಳಿಸಲಾಗಿದೆ')}</p>}
  </form>;
}
