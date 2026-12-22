import { useCallback, useEffect, useState, type FormEvent } from 'react';

import { useAuth } from '../../core/auth/AuthProvider';
import { useLocale } from '../../localization/LocaleProvider';
import { AgentCapacitySettings } from './AgentCapacitySettings';
import { AgentEarningSettings } from './AgentEarningSettings';
import { CommissionSettings } from './CommissionSettings';

interface ServicePincode {
  pincode: string;
  active: boolean;
  latitude: number | null;
  longitude: number | null;
}

export function DeliverySettingsPage() {
  const { request } = useAuth();
  const { t } = useLocale();
  const [pincodes, setPincodes] = useState<ServicePincode[]>([]);
  const [pincode, setPincode] = useState('');
  const [latitude, setLatitude] = useState('');
  const [longitude, setLongitude] = useState('');
  const [rate, setRate] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const load = useCallback(async () => {
    try {
      const [pins, pricing] = await Promise.all([
        request<{ pincodes: ServicePincode[] }>('/admin/service-pincodes'),
        request<{ customer_delivery_rate_paise_per_km: number | null }>('/admin/delivery-rate'),
      ]);
      setPincodes(pins.data.pincodes ?? []);
      setRate(pricing.data.customer_delivery_rate_paise_per_km?.toString() ?? '');
      setError('');
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : t('routing.requestFailed'));
    }
  }, [request, t]);

  useEffect(() => { void load(); }, [load]);

  async function savePincode(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const lat = Number(latitude);
    const lon = Number(longitude);
    if (!/^\d{6}$/.test(pincode) || !latitude.trim() || !longitude.trim() || !Number.isFinite(lat) || !Number.isFinite(lon) || lat < -90 || lat > 90 || lon < -180 || lon > 180) {
      setError(t('routing.invalidCoordinates'));
      return;
    }
    setBusy(true);
    try {
      await request('/admin/service-pincodes', { method: 'POST', body: { pincode, latitude: lat, longitude: lon } });
      setSuccess(t('routing.saved'));
      setPincode(''); setLatitude(''); setLongitude('');
      await load();
    } catch (failure) { setError(failure instanceof Error ? failure.message : t('routing.requestFailed')); }
    finally { setBusy(false); }
  }

  async function saveRate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const value = Number(rate);
    if (!Number.isSafeInteger(value) || value < 0 || value > 10000000) { setError(t('routing.invalidRate')); return; }
    setBusy(true);
    try {
      await request('/admin/delivery-rate', { method: 'PUT', body: { customer_delivery_rate_paise_per_km: value } });
      setSuccess(t('routing.saved'));
      setError('');
    } catch (failure) { setError(failure instanceof Error ? failure.message : t('routing.requestFailed')); }
    finally { setBusy(false); }
  }

  async function togglePincode(item: ServicePincode) {
    setBusy(true);
    try {
      await request(`/admin/service-pincodes/${item.pincode}`, { method: 'PATCH', body: { active: !item.active } });
      await load();
    } catch (failure) { setError(failure instanceof Error ? failure.message : t('routing.requestFailed')); }
    finally { setBusy(false); }
  }

  return <main className="space-y-6 p-6">
    <h1 className="text-2xl font-semibold text-brand-espresso">{t('routing.title')}</h1>
    {error && <p role="alert" className="text-red-700">{error}</p>}
    {success && <p role="status" className="text-green-700">{success}</p>}
    <form onSubmit={(event) => void savePincode(event)} className="card-surface grid gap-4 p-5 md:grid-cols-4">
      <label>{t('routing.pincode')}<input className="mt-1 w-full rounded border p-2" inputMode="numeric" value={pincode} onChange={(event) => setPincode(event.target.value)} /></label>
      <label>{t('routing.latitude')}<input className="mt-1 w-full rounded border p-2" inputMode="decimal" value={latitude} onChange={(event) => setLatitude(event.target.value)} /></label>
      <label>{t('routing.longitude')}<input className="mt-1 w-full rounded border p-2" inputMode="decimal" value={longitude} onChange={(event) => setLongitude(event.target.value)} /></label>
      <button className="rounded bg-brand-espresso px-4 py-2 text-white disabled:opacity-50" disabled={busy}>{t('routing.save')}</button>
    </form>
    <ul className="card-surface divide-y p-5">
      {pincodes.length === 0 && <li>{t('routing.empty')}</li>}
      {pincodes.map((item) => <li key={item.pincode} className="flex flex-wrap items-center justify-between gap-3 py-2">
        <span>{item.pincode} · {item.latitude ?? '—'}, {item.longitude ?? '—'}</span>
        <span className="flex gap-3">
          <button type="button" className="underline" onClick={() => { setPincode(item.pincode); setLatitude(item.latitude?.toString() ?? ''); setLongitude(item.longitude?.toString() ?? ''); }}>{t('routing.edit')}</button>
          <button type="button" className="underline disabled:opacity-50" disabled={busy} onClick={() => void togglePincode(item)}>{item.active ? t('routing.deactivate') : t('routing.activate')}</button>
        </span>
      </li>)}
    </ul>
    <form onSubmit={(event) => void saveRate(event)} className="card-surface flex flex-wrap items-end gap-4 p-5">
      <label>{t('routing.rate')}<input className="mt-1 block rounded border p-2" inputMode="numeric" value={rate} onChange={(event) => setRate(event.target.value)} /></label>
      <button className="rounded bg-brand-espresso px-4 py-2 text-white disabled:opacity-50" disabled={busy}>{t('routing.save')}</button>
    </form>
    <AgentCapacitySettings />
    <AgentEarningSettings />
    <CommissionSettings />
  </main>;
}
