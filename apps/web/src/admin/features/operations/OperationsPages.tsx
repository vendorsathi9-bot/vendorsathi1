import { useCallback, useEffect, useState } from 'react';
import { useAuth } from '../../core/auth/AuthProvider';
import { useLocale } from '../../localization/LocaleProvider';

const copy={
 en:{orderIntro:'Inspect order, payment and fulfilment states from the database.',orderVendor:'Order or vendor',status:'Status',all:'All',search:'Search',retry:'Retry',loadingOrders:'Loading orders…',emptyOrders:'No matching orders.',details:'Order details',close:'Close',cancel:'Cancel placed order',items:'Items',payments:'Payments',history:'Status history',more:'Load more',cancelReason:'Reason for cancelling this placed order',short:'Enter a reason of at least five characters.',auditIntro:'Administrative and financial activity, newest first.',searchAction:'Search action',loadingAudit:'Loading audit history…',emptyAudit:'No matching events.',actor:'actor',reason:'Reason',before:'Before',after:'After',loadError:'Unable to load records',cancelError:'Order was not cancelled',detailError:'Unable to load order'},
 kn:{orderIntro:'ಡೇಟಾಬೇಸ್‌ನಿಂದ ಆರ್ಡರ್, ಪಾವತಿ ಮತ್ತು ವಿತರಣೆಯ ಸ್ಥಿತಿಯನ್ನು ಪರಿಶೀಲಿಸಿ.',orderVendor:'ಆರ್ಡರ್ ಅಥವಾ ಮಾರಾಟಗಾರ',status:'ಸ್ಥಿತಿ',all:'ಎಲ್ಲಾ',search:'ಹುಡುಕಿ',retry:'ಮತ್ತೆ ಪ್ರಯತ್ನಿಸಿ',loadingOrders:'ಆರ್ಡರ್‌ಗಳನ್ನು ಲೋಡ್ ಮಾಡಲಾಗುತ್ತಿದೆ…',emptyOrders:'ಹೊಂದುವ ಆರ್ಡರ್‌ಗಳಿಲ್ಲ.',details:'ಆರ್ಡರ್ ವಿವರಗಳು',close:'ಮುಚ್ಚಿ',cancel:'ಇಟ್ಟ ಆರ್ಡರ್ ರದ್ದುಮಾಡಿ',items:'ಉತ್ಪನ್ನಗಳು',payments:'ಪಾವತಿಗಳು',history:'ಸ್ಥಿತಿ ಇತಿಹಾಸ',more:'ಇನ್ನಷ್ಟು ಲೋಡ್ ಮಾಡಿ',cancelReason:'ಈ ಆರ್ಡರ್ ರದ್ದುಗೊಳಿಸುವ ಕಾರಣ',short:'ಕನಿಷ್ಠ ಐದು ಅಕ್ಷರಗಳ ಕಾರಣ ನಮೂದಿಸಿ.',auditIntro:'ಆಡಳಿತ ಮತ್ತು ಹಣಕಾಸು ಚಟುವಟಿಕೆ, ಹೊಸದು ಮೊದಲು.',searchAction:'ಕ್ರಿಯೆ ಹುಡುಕಿ',loadingAudit:'ಆಡಿಟ್ ಇತಿಹಾಸ ಲೋಡ್ ಆಗುತ್ತಿದೆ…',emptyAudit:'ಹೊಂದುವ ಘಟನೆಗಳಿಲ್ಲ.',actor:'ಕರ್ತೃ',reason:'ಕಾರಣ',before:'ಮೊದಲು',after:'ನಂತರ',loadError:'ದಾಖಲೆಗಳನ್ನು ಲೋಡ್ ಮಾಡಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ',cancelError:'ಆರ್ಡರ್ ರದ್ದಾಗಲಿಲ್ಲ',detailError:'ಆರ್ಡರ್ ಲೋಡ್ ಮಾಡಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ'},
 hi:{orderIntro:'डेटाबेस से ऑर्डर, भुगतान और पूर्ति की स्थिति देखें।',orderVendor:'ऑर्डर या विक्रेता',status:'स्थिति',all:'सभी',search:'खोजें',retry:'फिर प्रयास करें',loadingOrders:'ऑर्डर लोड हो रहे हैं…',emptyOrders:'कोई मिलता ऑर्डर नहीं।',details:'ऑर्डर विवरण',close:'बंद करें',cancel:'दिया गया ऑर्डर रद्द करें',items:'वस्तुएँ',payments:'भुगतान',history:'स्थिति इतिहास',more:'और लोड करें',cancelReason:'यह ऑर्डर रद्द करने का कारण',short:'कम से कम पाँच अक्षरों का कारण दर्ज करें।',auditIntro:'प्रशासनिक और वित्तीय गतिविधि, नई पहले।',searchAction:'कार्रवाई खोजें',loadingAudit:'ऑडिट इतिहास लोड हो रहा है…',emptyAudit:'कोई मिलता रिकॉर्ड नहीं।',actor:'कर्ता',reason:'कारण',before:'पहले',after:'बाद में',loadError:'रिकॉर्ड लोड नहीं हो सके',cancelError:'ऑर्डर रद्द नहीं हुआ',detailError:'ऑर्डर लोड नहीं हो सका'}
} as const;
const statusCopy={
 en:{placed:'Placed',accepted:'Accepted',preparing:'Preparing',ready:'Ready',out_for_delivery:'Out for delivery',delivered:'Delivered',rejected:'Rejected',timed_out:'Timed out',cancelled:'Cancelled',failed:'Failed',pickup:'Pickup',delivery:'Delivery',upi:'UPI',cash:'Cash',udhaar:'Udhaar',paid:'Paid',pending:'Pending',expired:'Expired',refunded:'Refunded',not_needed:'Not needed'},
 kn:{placed:'ಇಡಲಾಗಿದೆ',accepted:'ಸ್ವೀಕರಿಸಲಾಗಿದೆ',preparing:'ತಯಾರಿಸಲಾಗುತ್ತಿದೆ',ready:'ಸಿದ್ಧ',out_for_delivery:'ವಿತರಣೆಯಲ್ಲಿದೆ',delivered:'ವಿತರಿಸಲಾಗಿದೆ',rejected:'ತಿರಸ್ಕರಿಸಲಾಗಿದೆ',timed_out:'ಸಮಯ ಮೀರಿದೆ',cancelled:'ರದ್ದಾಗಿದೆ',failed:'ವಿಫಲವಾಗಿದೆ',pickup:'ಪಿಕಪ್',delivery:'ವಿತರಣೆ',upi:'UPI',cash:'ನಗದು',udhaar:'ಉಧಾರ್',paid:'ಪಾವತಿಸಲಾಗಿದೆ',pending:'ಬಾಕಿ',expired:'ಅವಧಿ ಮುಗಿದಿದೆ',refunded:'ಮರುಪಾವತಿಸಲಾಗಿದೆ',not_needed:'ಅಗತ್ಯವಿಲ್ಲ'},
 hi:{placed:'दिया गया',accepted:'स्वीकृत',preparing:'तैयार हो रहा है',ready:'तैयार',out_for_delivery:'डिलीवरी पर',delivered:'डिलीवर हुआ',rejected:'अस्वीकृत',timed_out:'समय समाप्त',cancelled:'रद्द',failed:'विफल',pickup:'पिकअप',delivery:'डिलीवरी',upi:'UPI',cash:'नकद',udhaar:'उधार',paid:'भुगतान हुआ',pending:'लंबित',expired:'समाप्त',refunded:'रिफंड हुआ',not_needed:'आवश्यक नहीं'}
} as const;
function statusLabel(locale:keyof typeof statusCopy,value:string){return statusCopy[locale][value as keyof typeof statusCopy.en] ?? value.replaceAll('_',' ')}
type Order = { id: string; order_number: string; vendor: string; customer: string; order_status: string; payment_method: string; payment_status: string; fulfilment_type: string; total_paise: number; created_at: string };
type Audit = { id: string; actor: string; action: string; entity_type: string; entity_id: string; reason: string; before?: Record<string, unknown>; after?: Record<string, unknown>; created_at: string };
type OrderDetail = { order: Order; items: Array<{name:string;variant:string;quantity:number;line_total_paise:number}>; payments: Array<{method:string;status:string;amount_paise:number;created_at:string}>; events: Array<{from:string;to:string;actor:string;reason:string;created_at:string}> };
type Page<T> = { orders?: T[]; events?: T[]; has_more: boolean };

function useListing<T>(path: string, key: 'orders' | 'events', filter: string) {
  const { request } = useAuth(); const {locale}=useLocale();
  const [items, setItems] = useState<T[]>([]);
  const [offset, setOffset] = useState(0);
  const [more, setMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const load = useCallback(async (nextOffset: number) => {
    setLoading(true); setError('');
    try {
      const result = await request<Page<T>>(`${path}?limit=25&offset=${nextOffset}${filter}`);
      const rows = (result.data[key] ?? []) as T[];
      setItems(nextOffset === 0 ? rows : (current) => [...current, ...rows]);
      setOffset(nextOffset + rows.length); setMore(result.data.has_more);
    } catch (failure) { setError(failure instanceof Error ? failure.message : copy[locale].loadError); }
    finally { setLoading(false); }
  }, [request, path, key, filter]);
  useEffect(() => { void load(0); }, [load]);
  return { items, offset, more, loading, error, load };
}

export function OrdersPage() {
  const { request } = useAuth(); const {locale}=useLocale();const c=copy[locale];
  const [detail, setDetail] = useState<OrderDetail | null>(null);
  const [detailError, setDetailError] = useState('');
  async function cancel(id: string) { const reason = window.prompt(c.cancelReason)?.trim(); if (!reason) return; if (reason.length < 5) { setDetailError(c.short); return; } try { await request(`/admin/orders/${id}/cancel`, { method: 'POST', body: { reason } }); await inspect(id); await listing.load(0); } catch (failure) { setDetailError(failure instanceof Error ? failure.message : c.cancelError); } }
  async function inspect(id: string) { try { const result = await request<OrderDetail>(`/admin/orders/${id}`); setDetail(result.data); setDetailError(''); } catch (failure) { setDetailError(failure instanceof Error ? failure.message : c.detailError); } }
  const [status, setStatus] = useState('');
  const [draft, setDraft] = useState('');
  const [query, setQuery] = useState('');
  const listing = useListing<Order>('/admin/orders', 'orders', `&status=${encodeURIComponent(status)}&q=${encodeURIComponent(query)}`);
  return <section className="space-y-5">
    <p className="text-sm text-brand-brown">{c.orderIntro}</p>
    <form className="card-surface flex flex-wrap items-end gap-3 p-4" onSubmit={event => { event.preventDefault(); setQuery(draft.trim()); }}>
      <label className="text-sm">{c.orderVendor}<input className="mt-1 block rounded-lg border border-brand-border p-2" value={draft} maxLength={100} onChange={event => setDraft(event.target.value)} /></label>
      <label className="text-sm">{c.status}<select className="mt-1 block rounded-lg border border-brand-border p-2" value={status} onChange={event => setStatus(event.target.value)}><option value="">{c.all}</option>{['placed','accepted','preparing','ready','out_for_delivery','delivered','rejected','timed_out','cancelled','failed'].map(value => <option key={value} value={value}>{statusLabel(locale,value)}</option>)}</select></label>
      <button className="rounded-lg bg-brand-espresso px-4 py-2 text-white" type="submit">{c.search}</button>
    </form>
    {listing.error && <p role="alert" className="card-surface p-4 text-red-700">{listing.error} <button className="underline" onClick={() => void listing.load(0)}>{c.retry}</button></p>}
    {listing.loading && listing.offset === 0 && <p role="status">{c.loadingOrders}</p>}
    {!listing.loading && !listing.error && listing.items.length === 0 && <p className="card-surface p-5">{c.emptyOrders}</p>}
    <div className="space-y-3">{listing.items.map(order => <article className="card-surface p-4" key={order.id}><div className="flex flex-wrap justify-between gap-2"><button type="button" className="font-semibold underline" onClick={() => void inspect(order.id)}>{order.order_number}</button><time className="text-sm text-brand-brown" dateTime={order.created_at}>{new Date(order.created_at).toLocaleString(`${locale}-IN`, { timeZone: 'Asia/Kolkata' })} IST</time></div><p className="mt-2 text-sm">{order.vendor} · {order.customer} · ₹{(order.total_paise / 100).toFixed(2)}</p><p className="mt-1 text-sm text-brand-brown">{statusLabel(locale,order.order_status)} · {statusLabel(locale,order.fulfilment_type)} · {statusLabel(locale,order.payment_method)} / {statusLabel(locale,order.payment_status)}</p></article>)}</div>
    {detailError && <p role="alert" className="text-red-700">{detailError}</p>}
    {detail && <section className="card-surface space-y-3 p-5" aria-label={c.details}><div className="flex justify-between gap-2"><h2 className="text-lg font-semibold">{detail.order.order_number}</h2><button className="underline" onClick={() => setDetail(null)}>{c.close}</button></div><p>{detail.order.vendor} · {detail.order.customer}</p>{detail.order.order_status==='placed' && <button type="button" className="rounded border border-brand-border px-3 py-2" onClick={() => void cancel(detail.order.id)}>{c.cancel}</button>}<h3 className="font-semibold">{c.items}</h3><ul>{detail.items.map((item,index) => <li key={index}>{item.name} {item.variant} × {item.quantity} · ₹{(item.line_total_paise/100).toFixed(2)}</li>)}</ul><h3 className="font-semibold">{c.payments}</h3><ul>{detail.payments.map((item,index) => <li key={index}>{item.method} · {item.status} · ₹{(item.amount_paise/100).toFixed(2)}</li>)}</ul><h3 className="font-semibold">{c.history}</h3><ol>{detail.events.map((item,index) => <li key={index}>{item.from ? statusLabel(locale,item.from) : '—'} → {statusLabel(locale,item.to)} · {item.actor}{item.reason ? ` · ${item.reason}` : ''}</li>)}</ol></section>}
    {listing.more && <button disabled={listing.loading} className="rounded-lg border border-brand-border px-4 py-2 disabled:opacity-50" onClick={() => void listing.load(listing.offset)}>{c.more}</button>}
  </section>;
}

export function AuditPage() {
  const {locale}=useLocale();const c=copy[locale];
  const [draft, setDraft] = useState('');
  const [action, setAction] = useState('');
  const listing = useListing<Audit>('/admin/audit-logs', 'events', `&action=${encodeURIComponent(action)}`);
  return <section className="space-y-5">
    <p className="text-sm text-brand-brown">{c.auditIntro}</p>
    <form className="card-surface flex flex-wrap items-end gap-3 p-4" onSubmit={event => { event.preventDefault(); setAction(draft.trim()); }}><label className="text-sm">{c.searchAction}<input className="mt-1 block rounded-lg border border-brand-border p-2" value={draft} maxLength={120} onChange={event => setDraft(event.target.value)} /></label><button className="rounded-lg bg-brand-espresso px-4 py-2 text-white" type="submit">{c.search}</button></form>
    {listing.error && <p role="alert" className="card-surface p-4 text-red-700">{listing.error} <button className="underline" onClick={() => void listing.load(0)}>{c.retry}</button></p>}
    {listing.loading && listing.offset === 0 && <p role="status">{c.loadingAudit}</p>}
    {!listing.loading && !listing.error && listing.items.length === 0 && <p className="card-surface p-5">{c.emptyAudit}</p>}
    <ol className="space-y-3">{listing.items.map(event => <li className="card-surface p-4" key={event.id}><div className="flex flex-wrap justify-between gap-2"><strong>{event.action}</strong><time className="text-sm text-brand-brown" dateTime={event.created_at}>{new Date(event.created_at).toLocaleString(`${locale}-IN`, { timeZone: 'Asia/Kolkata' })} IST</time></div><p className="mt-2 break-all text-sm">{event.entity_type} {event.entity_id} · {c.actor} {event.actor}</p>{event.reason && <p className="mt-1 text-sm text-brand-brown">{c.reason}: {event.reason}</p>}{event.before && <p className="mt-1 break-all text-xs text-brand-brown">{c.before}: {JSON.stringify(event.before)}</p>}{event.after && <p className="mt-1 break-all text-xs text-brand-brown">{c.after}: {JSON.stringify(event.after)}</p>}</li>)}</ol>
    {listing.more && <button disabled={listing.loading} className="rounded-lg border border-brand-border px-4 py-2 disabled:opacity-50" onClick={() => void listing.load(listing.offset)}>{c.more}</button>}
  </section>;
}
