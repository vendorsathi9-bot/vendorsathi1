import { useCallback, useEffect, useRef, useState } from 'react';
import { useAuth } from '../../core/auth/AuthProvider';
import { useLocale } from '../../localization/LocaleProvider';

const copy={
 en:{title:'Finance',checks:'Reconciliation checks',checksNote:'Counts of records that need investigation. Zero means no mismatch was found by these checks.',udhaar:'Udhaar balance',upi:'Verified UPI payments',commission:'Commission snapshots',payout:'Agent payout batches',cash:'Cash handovers',weekly:'Weekly agent payouts',week:'Week starting Monday',create:'Create batch',emptyBatches:'No payout batches yet.',deliveries:'deliveries',view:'View items',cancel:'Cancel',items:'Batch items',noEarnings:'No earnings in this batch.',refunds:'Refund decisions',refundNote:'Requests are recorded for manual Razorpay Test Mode handling. Recording a request does not send a refund.',payment:'Verified UPI payment',select:'Select payment',available:'available',amount:'Amount (₹)',reason:'Reason',record:'Record request',noRefunds:'No refund requests yet.',noCash:'No cash handovers yet.',loadError:'Unable to load finance records',createError:'Unable to create batch',reference:'Enter the bank transfer or payment reference',updateError:'Unable to update batch',detailError:'Unable to load batch',invalidRefund:'Choose a payment, valid amount and reason of at least five characters.',refundConfirm:'Record this refund request for manual provider processing? This does not send money.',refundError:'Unable to record refund request'},
 kn:{title:'ಹಣಕಾಸು',checks:'ಹೊಂದಾಣಿಕೆ ಪರಿಶೀಲನೆಗಳು',checksNote:'ಪರಿಶೀಲನೆ ಅಗತ್ಯವಿರುವ ದಾಖಲೆಗಳ ಸಂಖ್ಯೆ. ಶೂನ್ಯ ಎಂದರೆ ಈ ಪರಿಶೀಲನೆಗಳಲ್ಲಿ ವ್ಯತ್ಯಾಸ ಕಂಡಿಲ್ಲ.',udhaar:'ಉಧಾರ್ ಬಾಕಿ',upi:'ಪರಿಶೀಲಿಸಿದ UPI ಪಾವತಿಗಳು',commission:'ಕಮಿಷನ್ ದಾಖಲೆಗಳು',payout:'ಏಜೆಂಟ್ ಪಾವತಿ ಬ್ಯಾಚ್‌ಗಳು',cash:'ನಗದು ಹಸ್ತಾಂತರಗಳು',weekly:'ವಾರದ ಏಜೆಂಟ್ ಪಾವತಿಗಳು',week:'ಸೋಮವಾರ ಆರಂಭವಾಗುವ ವಾರ',create:'ಬ್ಯಾಚ್ ರಚಿಸಿ',emptyBatches:'ಪಾವತಿ ಬ್ಯಾಚ್‌ಗಳಿಲ್ಲ.',deliveries:'ಡೆಲಿವರಿಗಳು',view:'ವಿವರ ನೋಡಿ',cancel:'ರದ್ದುಮಾಡಿ',items:'ಬ್ಯಾಚ್ ವಿವರಗಳು',noEarnings:'ಈ ಬ್ಯಾಚ್‌ನಲ್ಲಿ ಗಳಿಕೆ ಇಲ್ಲ.',refunds:'ಮರುಪಾವತಿ ನಿರ್ಧಾರಗಳು',refundNote:'ವಿನಂತಿಗಳನ್ನು Razorpay Test Mode ನಲ್ಲಿ ಕೈಯಾರೆ ನಿರ್ವಹಿಸಲು ದಾಖಲಿಸಲಾಗುತ್ತದೆ. ದಾಖಲಿಸುವುದರಿಂದ ಹಣ ಮರುಪಾವತಿಯಾಗುವುದಿಲ್ಲ.',payment:'ಪರಿಶೀಲಿಸಿದ UPI ಪಾವತಿ',select:'ಪಾವತಿ ಆಯ್ಕೆಮಾಡಿ',available:'ಲಭ್ಯ',amount:'ಮೊತ್ತ (₹)',reason:'ಕಾರಣ',record:'ವಿನಂತಿ ದಾಖಲಿಸಿ',noRefunds:'ಮರುಪಾವತಿ ವಿನಂತಿಗಳಿಲ್ಲ.',noCash:'ನಗದು ಹಸ್ತಾಂತರಗಳಿಲ್ಲ.',loadError:'ಹಣಕಾಸು ದಾಖಲೆಗಳನ್ನು ಲೋಡ್ ಮಾಡಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ',createError:'ಬ್ಯಾಚ್ ರಚಿಸಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ',reference:'ಬ್ಯಾಂಕ್ ವರ್ಗಾವಣೆ ಅಥವಾ ಪಾವತಿ ಉಲ್ಲೇಖ ನಮೂದಿಸಿ',updateError:'ಬ್ಯಾಚ್ ನವೀಕರಿಸಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ',detailError:'ಬ್ಯಾಚ್ ಲೋಡ್ ಮಾಡಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ',invalidRefund:'ಪಾವತಿ, ಮಾನ್ಯ ಮೊತ್ತ ಮತ್ತು ಕನಿಷ್ಠ ಐದು ಅಕ್ಷರಗಳ ಕಾರಣ ಆಯ್ಕೆಮಾಡಿ.',refundConfirm:'ಕೈಯಾರೆ ನಿರ್ವಹಿಸಲು ಈ ಮರುಪಾವತಿ ವಿನಂತಿಯನ್ನು ದಾಖಲಿಸಬೇಕೇ? ಇದರಿಂದ ಹಣ ಕಳುಹಿಸಲಾಗುವುದಿಲ್ಲ.',refundError:'ಮರುಪಾವತಿ ವಿನಂತಿ ದಾಖಲಿಸಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ'},
 hi:{title:'वित्त',checks:'मिलान जाँच',checksNote:'जाँच की ज़रूरत वाले रिकॉर्ड की संख्या। शून्य का अर्थ है कि इन जाँचों में अंतर नहीं मिला।',udhaar:'उधार शेष',upi:'सत्यापित UPI भुगतान',commission:'कमीशन रिकॉर्ड',payout:'एजेंट भुगतान बैच',cash:'नकद हस्तांतरण',weekly:'साप्ताहिक एजेंट भुगतान',week:'सोमवार से शुरू सप्ताह',create:'बैच बनाएँ',emptyBatches:'अभी कोई भुगतान बैच नहीं।',deliveries:'डिलीवरी',view:'विवरण देखें',cancel:'रद्द करें',items:'बैच विवरण',noEarnings:'इस बैच में कोई कमाई नहीं।',refunds:'रिफंड निर्णय',refundNote:'अनुरोध Razorpay Test Mode में मैनुअल प्रक्रिया के लिए दर्ज होते हैं। अनुरोध दर्ज करने से पैसा वापस नहीं जाता।',payment:'सत्यापित UPI भुगतान',select:'भुगतान चुनें',available:'उपलब्ध',amount:'राशि (₹)',reason:'कारण',record:'अनुरोध दर्ज करें',noRefunds:'अभी कोई रिफंड अनुरोध नहीं।',noCash:'अभी कोई नकद हस्तांतरण नहीं।',loadError:'वित्तीय रिकॉर्ड लोड नहीं हो सके',createError:'बैच नहीं बनाया जा सका',reference:'बैंक ट्रांसफ़र या भुगतान संदर्भ दर्ज करें',updateError:'बैच अपडेट नहीं हो सका',detailError:'बैच लोड नहीं हो सका',invalidRefund:'भुगतान, सही राशि और कम से कम पाँच अक्षरों का कारण चुनें।',refundConfirm:'मैनुअल प्रक्रिया के लिए यह रिफंड अनुरोध दर्ज करें? इससे पैसा नहीं भेजा जाएगा।',refundError:'रिफंड अनुरोध दर्ज नहीं हो सका'}
} as const;
type Batch = { id: string; week_start: string; week_end: string; status: string; total_paise: number; item_count: number; payment_reference?: string };
type Reconciliation = { credit_balance_mismatches:number; paid_upi_mismatches:number; commission_mismatches:number; payout_batch_mismatches:number; cash_handover_mismatches:number };
type Refund = { id: string; payment_id: string; order_number: string; amount_paise: number; status: string; reason: string; created_at: string };
type RefundablePayment = { id: string; order_number: string; amount_paise: number; reserved_paise: number };
type Handover = { id: string; order_number: string; amount_paise: number; status: string; agent_name: string; recorded_at: string };

export function FinancePage() {
  const { request } = useAuth(); const {locale}=useLocale();const c=copy[locale];
  const [batches, setBatches] = useState<Batch[]>([]);
  const [reconciliation, setReconciliation] = useState<Reconciliation | null>(null);
  const [refunds, setRefunds] = useState<Refund[]>([]);
  const [refundable, setRefundable] = useState<RefundablePayment[]>([]);
  const refundKeyRef = useRef<string | null>(null);
  const [refundPayment, setRefundPayment] = useState('');
  const [refundAmount, setRefundAmount] = useState('');
  const [refundReason, setRefundReason] = useState('');
  const [handovers, setHandovers] = useState<Handover[]>([]);
  const [week, setWeek] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [selected, setSelected] = useState<string | null>(null);
  const [items, setItems] = useState<Array<{ request_id: string; agent_phone: string; amount_paise: number }>>([]);
  const load = useCallback(async () => {
    try {
      const [payouts, cash, refundRows, paymentRows, checks] = await Promise.all([
        request<{ batches: Batch[] }>('/admin/payout-batches'),
        request<{ handovers: Handover[] }>('/admin/cash-handovers'),
        request<{ refunds: Refund[] }>('/admin/refunds'),
        request<{ payments: RefundablePayment[] }>('/admin/refundable-payments'),
        request<{ reconciliation: Reconciliation }>('/admin/finance/reconciliation'),
      ]);
      setBatches(payouts.data.batches ?? []);
      setHandovers(cash.data.handovers ?? []);
      setRefunds(refundRows.data.refunds ?? []); setRefundable(paymentRows.data.payments ?? []); setReconciliation(checks.data.reconciliation);
      setError('');
    } catch (failure) { setError(failure instanceof Error ? failure.message : c.loadError); }
  }, [request]);
  useEffect(() => { void load(); }, [load]);
  async function create() {
    setBusy(true);
    try { await request('/admin/payout-batches', { method: 'POST', body: { week_start: week } }); setWeek(''); await load(); }
    catch (failure) { setError(failure instanceof Error ? failure.message : c.createError); }
    finally { setBusy(false); }
  }
  async function advance(batch: Batch, action: string) {
    let reference = '';
    if (action === 'record') { reference = window.prompt(c.reference)?.trim() ?? ''; if (reference.length < 3) return; }
    setBusy(true);
    try { await request(`/admin/payout-batches/${batch.id}/${action}`, { method: 'POST', body: { payment_reference: reference } }); await load(); }
    catch (failure) { setError(failure instanceof Error ? failure.message : c.updateError); }
    finally { setBusy(false); }
  }
  async function detail(id: string) {
    try { const result = await request<{ items: typeof items }>(`/admin/payout-batches/${id}`); setSelected(id); setItems(result.data.items ?? []); }
    catch (failure) { setError(failure instanceof Error ? failure.message : c.detailError); }
  }
  async function requestRefund() {
    const payment = refundable.find(item => item.id === refundPayment);
    const amountPaise = Math.round(Number(refundAmount) * 100);
    if (!payment || !Number.isSafeInteger(amountPaise) || amountPaise < 1 || amountPaise > payment.amount_paise - payment.reserved_paise || refundReason.trim().length < 5) { setError(c.invalidRefund); return; }
    if (!window.confirm(c.refundConfirm)) return;
    setBusy(true);
    refundKeyRef.current ??= crypto.randomUUID();
    try { await request('/admin/refunds', { method: 'POST', headers: { 'Idempotency-Key': refundKeyRef.current }, body: { payment_id: payment.id, amount_paise: amountPaise, reason: refundReason.trim() } }); refundKeyRef.current = null; setRefundAmount(''); setRefundReason(''); setRefundPayment(''); await load(); }
    catch (failure) { setError(failure instanceof Error ? failure.message : c.refundError); }
    finally { setBusy(false); }
  }
  const next: Record<string, string> = { draft: 'review', reviewed: 'approve', approved: 'record' };
  return <main className="space-y-6 p-6">
    <h1 className="text-2xl font-semibold text-brand-espresso">{c.title}</h1>
    {error && <p role="alert" className="text-red-700">{error}</p>}
    {reconciliation && <section className="card-surface space-y-3 p-5"><h2 className="text-lg font-semibold">{c.checks}</h2><p className="text-sm text-brand-brown">{c.checksNote}</p><ul className="grid gap-2 sm:grid-cols-2"><li>{c.udhaar}: {reconciliation.credit_balance_mismatches}</li><li>{c.upi}: {reconciliation.paid_upi_mismatches}</li><li>{c.commission}: {reconciliation.commission_mismatches}</li><li>{c.payout}: {reconciliation.payout_batch_mismatches}</li><li>{c.cash}: {reconciliation.cash_handover_mismatches}</li></ul></section>}
    <section className="card-surface space-y-4 p-5">
      <h2 className="text-lg font-semibold">{c.weekly}</h2>
      <div className="flex flex-wrap items-end gap-3"><label>{c.week}<input className="mt-1 block rounded border p-2" type="date" value={week} onChange={(event) => setWeek(event.target.value)} /></label><button type="button" className="rounded bg-brand-espresso px-4 py-2 text-white disabled:opacity-50" disabled={busy || !week} onClick={() => void create()}>{c.create}</button></div>
      {batches.length === 0 && <p>{c.emptyBatches}</p>}
      <ul className="divide-y">{batches.map((batch) => <li key={batch.id} className="flex flex-wrap items-center justify-between gap-3 py-3"><span>{batch.week_start.slice(0,10)} · {batch.status} · {batch.item_count} {c.deliveries} · ₹{(batch.total_paise / 100).toFixed(2)}</span><span className="flex gap-3"><button type="button" className="underline" onClick={() => void detail(batch.id)}>{c.view}</button>{next[batch.status] && <button type="button" className="underline disabled:opacity-50" disabled={busy} onClick={() => void advance(batch, next[batch.status])}>{next[batch.status]}</button>}{batch.status === 'draft' && <button type="button" className="underline disabled:opacity-50" disabled={busy} onClick={() => void advance(batch, 'cancel')}>{c.cancel}</button>}</span></li>)}</ul>
      {selected && <div className="rounded border p-3"><h3 className="font-semibold">{c.items}</h3>{items.length === 0 ? <p>{c.noEarnings}</p> : <ul>{items.map((item) => <li key={item.request_id}>{item.agent_phone} · ₹{(item.amount_paise / 100).toFixed(2)}</li>)}</ul>}</div>}
    </section>
    <section className="card-surface space-y-4 p-5"><h2 className="text-lg font-semibold">{c.refunds}</h2><p className="text-sm text-brand-brown">{c.refundNote}</p><div className="flex flex-wrap items-end gap-3"><label>{c.payment}<select className="mt-1 block max-w-full rounded border p-2" value={refundPayment} onChange={event => { refundKeyRef.current = null; setRefundPayment(event.target.value); }}><option value="">{c.select}</option>{refundable.filter(item => item.amount_paise > item.reserved_paise).map(item => <option key={item.id} value={item.id}>{item.order_number} · {c.available} ₹{((item.amount_paise-item.reserved_paise)/100).toFixed(2)}</option>)}</select></label><label>{c.amount}<input className="mt-1 block rounded border p-2" type="number" min="0.01" step="0.01" value={refundAmount} onChange={event => { refundKeyRef.current = null; setRefundAmount(event.target.value); }} /></label><label>{c.reason}<input className="mt-1 block rounded border p-2" maxLength={1000} value={refundReason} onChange={event => { refundKeyRef.current = null; setRefundReason(event.target.value); }} /></label><button type="button" disabled={busy} onClick={() => void requestRefund()} className="rounded bg-brand-espresso px-4 py-2 text-white disabled:opacity-50">{c.record}</button></div>{refunds.length === 0 ? <p>{c.noRefunds}</p> : <ul className="divide-y">{refunds.map(item => <li key={item.id} className="py-2">{item.order_number} · ₹{(item.amount_paise/100).toFixed(2)} · {item.status} · {item.reason}</li>)}</ul>}</section>
    <section className="card-surface space-y-3 p-5"><h2 className="text-lg font-semibold">{c.cash}</h2>{handovers.length === 0 ? <p>{c.noCash}</p> : <ul className="divide-y">{handovers.map((item) => <li key={item.id} className="py-2">{item.order_number} · {item.agent_name} · ₹{(item.amount_paise / 100).toFixed(2)} · {item.status}</li>)}</ul>}</section>
  </main>;
}
