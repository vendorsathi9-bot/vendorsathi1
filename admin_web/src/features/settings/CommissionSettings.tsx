import { useCallback, useEffect, useState } from 'react';
import { useAuth } from '../../core/auth/AuthProvider';
import { useLocale } from '../../localization/LocaleProvider';

type Settings = { basis: 'order_subtotal' | 'total_order_amount'; rate_basis_points: number };
const copy={
 en:{heading:'Commission',intro:'The rate and basis are saved on each new order.',retry:'Retry',basis:'Basis',subtotal:'Product subtotal',total:'Total order amount',rate:'Rate (%)',save:'Save commission',invalid:'Enter a rate from 0% to 100%.',confirm:'Apply this commission rate to new orders? Existing orders keep their saved rate.',saved:'Commission settings saved.',loadError:'Unable to load commission settings',saveError:'Unable to save commission settings'},
 kn:{heading:'ಕಮಿಷನ್',intro:'ದರ ಮತ್ತು ಆಧಾರವನ್ನು ಪ್ರತಿ ಹೊಸ ಆರ್ಡರ್‌ನಲ್ಲಿ ಉಳಿಸಲಾಗುತ್ತದೆ.',retry:'ಮತ್ತೆ ಪ್ರಯತ್ನಿಸಿ',basis:'ಆಧಾರ',subtotal:'ಉತ್ಪನ್ನಗಳ ಉಪಮೊತ್ತ',total:'ಒಟ್ಟು ಆರ್ಡರ್ ಮೊತ್ತ',rate:'ದರ (%)',save:'ಕಮಿಷನ್ ಉಳಿಸಿ',invalid:'0% ರಿಂದ 100% ವರೆಗಿನ ದರ ನಮೂದಿಸಿ.',confirm:'ಈ ಕಮಿಷನ್ ದರವನ್ನು ಹೊಸ ಆರ್ಡರ್‌ಗಳಿಗೆ ಅನ್ವಯಿಸಬೇಕೇ? ಹಳೆಯ ಆರ್ಡರ್‌ಗಳ ದರ ಉಳಿಯುತ್ತದೆ.',saved:'ಕಮಿಷನ್ ಸೆಟ್ಟಿಂಗ್‌ಗಳನ್ನು ಉಳಿಸಲಾಗಿದೆ.',loadError:'ಕಮಿಷನ್ ಸೆಟ್ಟಿಂಗ್‌ಗಳನ್ನು ಲೋಡ್ ಮಾಡಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ',saveError:'ಕಮಿಷನ್ ಸೆಟ್ಟಿಂಗ್‌ಗಳನ್ನು ಉಳಿಸಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ'},
 hi:{heading:'कमीशन',intro:'दर और आधार हर नए ऑर्डर के साथ सहेजे जाते हैं।',retry:'फिर प्रयास करें',basis:'आधार',subtotal:'उत्पाद उप-योग',total:'कुल ऑर्डर राशि',rate:'दर (%)',save:'कमीशन सहेजें',invalid:'0% से 100% तक की दर दर्ज करें।',confirm:'यह कमीशन दर नए ऑर्डर पर लागू करें? पुराने ऑर्डर की सहेजी हुई दर बनी रहेगी।',saved:'कमीशन सेटिंग सहेजी गई।',loadError:'कमीशन सेटिंग लोड नहीं हो सकी',saveError:'कमीशन सेटिंग सहेजी नहीं जा सकी'}
} as const;
export function CommissionSettings() {
  const { request } = useAuth(); const {locale}=useLocale();const c=copy[locale];
  const [value, setValue] = useState<Settings | null>(null);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => { try { const result = await request<{ settings: Settings }>('/admin/settings/commission'); setValue(result.data.settings); setError(''); } catch (failure) { setError(failure instanceof Error ? failure.message : c.loadError); } }, [request]);
  useEffect(() => { void load(); }, [load]);
  async function save() {
    if (!value || !Number.isInteger(value.rate_basis_points) || value.rate_basis_points < 0 || value.rate_basis_points > 10000) { setError(c.invalid); return; }
    if (!window.confirm(c.confirm)) return;
    setBusy(true); setError(''); setMessage('');
    try { await request('/admin/settings/commission', { method: 'PATCH', body: value }); setMessage(c.saved); }
    catch (failure) { setError(failure instanceof Error ? failure.message : c.saveError); }
    finally { setBusy(false); }
  }
  return <section className="card-surface space-y-4 p-5" aria-labelledby="commission-heading"><h2 id="commission-heading" className="text-lg font-semibold">{c.heading}</h2><p className="text-sm text-brand-brown">{c.intro}</p>
    {error && <p role="alert" className="text-red-700">{error} <button type="button" className="underline" onClick={() => void load()}>{c.retry}</button></p>}{message && <p role="status" className="text-green-700">{message}</p>}
    {value && <div className="flex flex-wrap items-end gap-4"><label className="text-sm">{c.basis}<select className="mt-1 block rounded border p-2" value={value.basis} onChange={event => setValue({ ...value, basis: event.target.value as Settings['basis'] })}><option value="order_subtotal">{c.subtotal}</option><option value="total_order_amount">{c.total}</option></select></label><label className="text-sm">{c.rate}<input className="mt-1 block rounded border p-2" type="number" min="0" max="100" step="0.01" value={value.rate_basis_points / 100} onChange={event => setValue({ ...value, rate_basis_points: Math.round(Number(event.target.value) * 100) })} /></label><button type="button" className="rounded bg-brand-espresso px-4 py-2 text-white disabled:opacity-50" disabled={busy} onClick={() => void save()}>{c.save}</button></div>}
  </section>;
}
