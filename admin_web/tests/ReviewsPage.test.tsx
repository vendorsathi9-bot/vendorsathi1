import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ReviewsPage } from '../src/features/reviews/ReviewsPage';
import { LocaleProvider } from '../src/localization/LocaleProvider';

const { requestMock } = vi.hoisted(() => ({ requestMock: vi.fn() }));
vi.mock('../src/core/auth/AuthProvider', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../src/core/auth/AuthProvider')>();
  return { ...actual, useAuth: () => ({ request: requestMock }) };
});
const review = { id: 'review-1', customer_name: 'Customer', vendor_name: 'Vendor', product_name: '', product_id: null, order_number: 'ORDER-1', rating: 4, review_text: 'Good service', status: 'published', created_at: '2026-01-01T00:00:00Z' };

beforeEach(() => {
  requestMock.mockReset();
  requestMock.mockImplementation(async (path: string, options?: { method?: string }) => {
    if (path.startsWith('/admin/reviews?')) return { data: { reviews: [review], cursor: '' } };
    if (path === '/admin/reviews/review-1/remove' && options?.method === 'POST') return { data: { review: { ...review, status: 'removed' } } };
    throw new Error('Unexpected request');
  });
});

describe('ReviewsPage', () => {
  it('requires a reason and submits moderation to the admin API', async () => {
    const user = userEvent.setup();
    render(<LocaleProvider><ReviewsPage /></LocaleProvider>);
    await screen.findByText('Good service');
    await user.click(screen.getByRole('button', { name: 'Remove review' }));
    const confirm = screen.getByRole('button', { name: 'Confirm removal' });
    expect(confirm).toBeDisabled();
    await user.type(screen.getByRole('textbox', { name: 'Reason for removal' }), 'Inappropriate content');
    await user.click(confirm);
    await waitFor(() => expect(requestMock).toHaveBeenCalledWith('/admin/reviews/review-1/remove', { method: 'POST', body: { reason: 'Inappropriate content' } }));
  });
});
