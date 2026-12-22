import { useCallback, useEffect, useState } from 'react';
import { useAuth } from '../../core/auth/AuthProvider';
import { useLocale } from '../../localization/LocaleProvider';

type Review = {
  id: string;
  customer_name: string;
  vendor_name: string;
  product_name: string;
  product_id: string | null;
  order_number: string;
  rating: number;
  review_text: string;
  status: 'published' | 'removed';
  created_at: string;
};
type ReviewResponse = { reviews: Review[]; cursor: string };
type CopyKey = 'title' | 'published' | 'removed' | 'all' | 'empty' | 'retry' | 'loadMore' | 'remove' | 'reason' | 'confirm' | 'cancel' | 'error' | 'order' | 'vendor' | 'product';
const copy: Record<'en' | 'hi' | 'kn', Record<CopyKey, string>> = {
  en: { title: 'Customer reviews', published: 'Published', removed: 'Removed', all: 'All', empty: 'No reviews found', retry: 'Retry', loadMore: 'Load more', remove: 'Remove review', reason: 'Reason for removal', confirm: 'Confirm removal', cancel: 'Cancel', error: 'Could not load reviews', order: 'Order', vendor: 'Vendor', product: 'Product' },
  hi: { title: 'ग्राहक समीक्षाएँ', published: 'प्रकाशित', removed: 'हटाई गईं', all: 'सभी', empty: 'कोई समीक्षा नहीं मिली', retry: 'पुनः प्रयास', loadMore: 'और लोड करें', remove: 'समीक्षा हटाएँ', reason: 'हटाने का कारण', confirm: 'हटाने की पुष्टि करें', cancel: 'रद्द करें', error: 'समीक्षाएँ लोड नहीं हो सकीं', order: 'ऑर्डर', vendor: 'विक्रेता', product: 'उत्पाद' },
  kn: { title: 'ಗ್ರಾಹಕರ ವಿಮರ್ಶೆಗಳು', published: 'ಪ್ರಕಟಿತ', removed: 'ತೆಗೆದುಹಾಕಲಾಗಿದೆ', all: 'ಎಲ್ಲಾ', empty: 'ವಿಮರ್ಶೆಗಳು ಕಂಡುಬಂದಿಲ್ಲ', retry: 'ಮತ್ತೆ ಪ್ರಯತ್ನಿಸಿ', loadMore: 'ಇನ್ನಷ್ಟು ಲೋಡ್ ಮಾಡಿ', remove: 'ವಿಮರ್ಶೆ ತೆಗೆದುಹಾಕಿ', reason: 'ತೆಗೆದುಹಾಕುವ ಕಾರಣ', confirm: 'ತೆಗೆದುಹಾಕುವುದನ್ನು ದೃಢೀಕರಿಸಿ', cancel: 'ರದ್ದುಮಾಡಿ', error: 'ವಿಮರ್ಶೆಗಳನ್ನು ಲೋಡ್ ಮಾಡಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ', order: 'ಆದೇಶ', vendor: 'ಮಾರಾಟಗಾರ', product: 'ಉತ್ಪನ್ನ' },
};

export function ReviewsPage() {
  const { request } = useAuth();
  const { locale } = useLocale();
  const t = (key: CopyKey) => copy[locale][key];
  const [reviews, setReviews] = useState<Review[]>([]);
  const [cursor, setCursor] = useState('');
  const [filter, setFilter] = useState<'published' | 'removed' | 'all'>('published');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [target, setTarget] = useState<Review | null>(null);
  const [reason, setReason] = useState('');
  const [busy, setBusy] = useState(false);

  const load = useCallback(async (next = '') => {
    setLoading(true);
    setError('');
    try {
      const params = new URLSearchParams({ limit: '20', include_removed: filter === 'published' ? 'false' : 'true' });
      if (next) params.set('cursor', next);
      const response = await request<ReviewResponse>(`/admin/reviews?${params}`);
      const fetched = response.data.reviews.filter((item) => filter === 'all' || item.status === filter);
      setReviews((previous) => next ? [...previous, ...fetched] : fetched);
      setCursor(response.data.cursor || '');
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : t('error'));
    } finally {
      setLoading(false);
    }
  }, [filter, request]);

  useEffect(() => { void load(); }, [load]);

  async function remove() {
    if (!target || !reason.trim() || busy) return;
    setBusy(true);
    setError('');
    try {
      await request(`/admin/reviews/${target.id}/remove`, { method: 'POST', body: { reason: reason.trim() } });
      setTarget(null);
      setReason('');
      await load();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : t('error'));
    } finally {
      setBusy(false);
    }
  }

  return <section className="space-y-5" aria-busy={loading || busy}>
    <div className="flex flex-wrap items-center justify-between gap-3">
      <h1 className="text-2xl font-semibold text-brand-espresso">{t('title')}</h1>
      <select aria-label={t('title')} className="rounded-xl border border-brand-border bg-white px-3 py-2" value={filter} onChange={(event) => setFilter(event.target.value as typeof filter)}>
        <option value="published">{t('published')}</option><option value="removed">{t('removed')}</option><option value="all">{t('all')}</option>
      </select>
    </div>
    {error && <div role="alert" className="rounded-xl border border-red-300 p-3 text-red-800">{error} <button className="underline" type="button" onClick={() => void load()}>{t('retry')}</button></div>}
    {loading && reviews.length === 0 && <p className="card-surface p-5" role="status">{t('title')}…</p>}
    {!loading && reviews.length === 0 && !cursor && <p className="card-surface p-5">{t('empty')}</p>}
    <ul className="space-y-3">
      {reviews.map((review) => <li key={review.id} className="card-surface min-w-0 p-5">
        <div className="flex flex-wrap justify-between gap-2"><strong className="break-words">{review.customer_name} · {review.rating}/5</strong><span>{review.status === 'removed' ? t('removed') : t('published')}</span></div>
        <p className="mt-2 break-words text-sm text-brand-brown">{t('vendor')}: {review.vendor_name} · {t('order')}: {review.order_number}{review.product_id ? ` · ${t('product')}: ${review.product_name}` : ''}</p>
        {review.review_text && <p className="mt-3 whitespace-pre-wrap break-words">{review.review_text}</p>}
        <p className="mt-2 text-xs text-brand-brown">{new Date(review.created_at).toLocaleString(locale === 'kn' ? 'kn-IN' : locale === 'hi' ? 'hi-IN' : 'en-IN')}</p>
        {review.status === 'published' && <button type="button" onClick={() => { setTarget(review); setReason(''); }} className="mt-3 rounded-full border border-red-300 px-4 py-2 text-sm text-red-800">{t('remove')}</button>}
      </li>)}
    </ul>
    {cursor && <button type="button" disabled={loading} onClick={() => void load(cursor)} className="rounded-full bg-brand-yellow px-4 py-2 font-medium">{t('loadMore')}</button>}
    {target && <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" role="presentation">
      <div role="dialog" aria-modal="true" aria-labelledby="remove-review-title" className="card-surface w-full max-w-md space-y-4 p-6">
        <h2 id="remove-review-title" className="text-xl font-semibold">{t('remove')}</h2>
        <label className="block text-sm font-medium">{t('reason')}<textarea autoFocus required maxLength={1000} value={reason} onChange={(event) => setReason(event.target.value)} className="mt-2 w-full rounded-xl border border-brand-border p-3" /></label>
        <div className="flex justify-end gap-2"><button type="button" disabled={busy} onClick={() => setTarget(null)} className="rounded-full border px-4 py-2">{t('cancel')}</button><button type="button" disabled={busy || !reason.trim()} onClick={() => void remove()} className="rounded-full bg-red-700 px-4 py-2 text-white disabled:opacity-50">{t('confirm')}</button></div>
      </div>
    </div>}
  </section>;
}
