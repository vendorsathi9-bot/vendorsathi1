import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { useAuth } from '../../core/auth/AuthProvider';
import { useLocale } from '../../localization/LocaleProvider';

export function AgentCapacitySettings() {
  const { request } = useAuth();
  const { locale } = useLocale();
  const label = (en: string, hi: string, kn: string) => locale === 'hi' ? hi : locale === 'kn' ? kn : en;
  const [value, setValue] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [saved, setSaved] = useState(false);
  const load = useCallback(async () => {
    try {
      const result = await request<{ max_active_deliveries: number | null }>('/admin/settings/agent-capacity');
      setValue(result.data.max_active_deliveries?.toString() ?? '');
      setError('');
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'Request failed'); }
  }, [request]);
  useEffect(() => { void load(); }, [load]);
  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const cap = Number(value);
    if (!Number.isInteger(cap) || cap < 1 || cap > 20) { setError(label('Enter a number from 1 to 20.','1 से 20 तक संख्या दर्ज करें।','1 ರಿಂದ 20 ರವರೆಗೆ ಸಂಖ್ಯೆಯನ್ನು ನಮೂದಿಸಿ.')); return; }
    setBusy(true); setSaved(false); setError('');
    try {
      await request('/admin/settings/agent-capacity', { method: 'PUT', body: { max_active_deliveries: cap } });
      setSaved(true);
    } catch (cause) { setError(cause instanceof Error ? cause.message : 'Request failed'); }
    finally { setBusy(false); }
  }
  return <form onSubmit={(event) => void save(event)} className="card-surface space-y-4 p-5">
    <h2 className="text-lg font-semibold text-brand-espresso">{label('Agent delivery capacity','एजेंट डिलीवरी सीमा','ಏಜೆಂಟ್ ವಿತರಣಾ ಮಿತಿ')}</h2>
    <label className="block">{label('Maximum active deliveries per agent','प्रति एजेंट अधिकतम सक्रिय डिलीवरी','ಪ್ರತಿ ಏಜೆಂಟ್ ಗರಿಷ್ಠ ಸಕ್ರಿಯ ವಿತರಣೆಗಳು')}
      <input className="mt-2 block w-32 rounded border p-2" type="number" min="1" max="20" required value={value} onChange={(event) => setValue(event.target.value)} />
    </label>
    <button disabled={busy} className="rounded bg-brand-espresso px-4 py-2 text-white disabled:opacity-50">{label('Save capacity','सीमा सहेजें','ಮಿತಿಯನ್ನು ಉಳಿಸಿ')}</button>
    {error && <p role="alert" className="text-red-700">{error}</p>}
    {saved && <p role="status" className="text-green-700">{label('Capacity saved','सीमा सहेजी गई','ಮಿತಿಯನ್ನು ಉಳಿಸಲಾಗಿದೆ')}</p>}
  </form>;
}
