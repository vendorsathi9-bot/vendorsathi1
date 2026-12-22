import { useCallback, useEffect, useState } from 'react';
import { useAuth } from '../../core/auth/AuthProvider';

type Request = { id: string; order_number: string; vendor_name: string; status: string; accept_expires_at: string; estimated_earning_paise: number };
export function DeliveriesPage() {
  const { request } = useAuth();
  const [rows, setRows] = useState<Request[]>([]);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState<string | null>(null);
  const load = useCallback(async () => { try { const response = await request<{ requests: Request[] }>('/admin/delivery-requests/escalated'); setRows(response.data.requests ?? []); setError(''); } catch (failure) { setError(failure instanceof Error ? failure.message : 'Unable to load requests'); } }, [request]);
  useEffect(() => { void load(); }, [load]);
  async function reoffer(id: string) { setBusy(id); try { await request(`/admin/delivery-requests/${id}/reoffer`, { method: 'POST', body: {} }); await load(); } catch (failure) { setError(failure instanceof Error ? failure.message : 'Unable to reoffer request'); } finally { setBusy(null); } }
  return <main className="space-y-6 p-6"><h1 className="text-2xl font-semibold text-brand-espresso">Delivery escalation</h1><p>Review expired requests and offer them to available agents for another 10 minutes.</p>{error && <p role="alert" className="text-red-700">{error}</p>}<section className="card-surface p-5">{rows.length === 0 ? <p>No expired requests need review.</p> : <ul className="divide-y">{rows.map((item) => <li key={item.id} className="flex flex-wrap items-center justify-between gap-3 py-3"><span>{item.order_number} · {item.vendor_name} · {item.status} · ₹{(item.estimated_earning_paise / 100).toFixed(2)}</span><button type="button" className="rounded bg-brand-espresso px-4 py-2 text-white disabled:opacity-50" disabled={busy !== null} onClick={() => void reoffer(item.id)}>Offer again</button></li>)}</ul>}</section></main>;
}
