import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { OrdersPage } from '../src/features/operations/OperationsPages';
import { LocaleProvider } from '../src/localization/LocaleProvider';

const { requestMock } = vi.hoisted(() => ({ requestMock: vi.fn() }));
vi.mock('../src/core/auth/AuthProvider', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../src/core/auth/AuthProvider')>();
  return { ...actual, useAuth: () => ({ request: requestMock }) };
});
const order = { id: 'order-1', order_number: 'VSA-001', vendor: 'Market', customer: 'Anu', order_status: 'placed', payment_method: 'udhaar', payment_status: 'paid', fulfilment_type: 'pickup', total_paise: 12345, created_at: '2026-12-02T10:00:00Z' };

beforeEach(() => {
  requestMock.mockReset();
  requestMock.mockImplementation(async (path: string, options?: {method?: string}) => {
    if (path.startsWith('/admin/orders?')) return {data: {orders: [order], has_more: false}};
    if (path === '/admin/orders/order-1' && !options) return {data: {order, items: [], payments: [], events: []}};
    if (path === '/admin/orders/order-1/cancel' && options?.method === 'POST') return {data: {status: 'cancelled'}};
    throw new Error('Unexpected request');
  });
});

describe('Admin orders', () => {
  it('requires a reason before submitting a placed order cancellation', async () => {
    const user = userEvent.setup();
    const prompt = vi.spyOn(window, 'prompt').mockReturnValueOnce('no').mockReturnValueOnce('Customer requested cancellation');
    render(<LocaleProvider><OrdersPage /></LocaleProvider>);
    await user.click(await screen.findByRole('button', {name: 'VSA-001'}));
    const cancel = await screen.findByRole('button', {name: 'Cancel placed order'});
    await user.click(cancel);
    expect(requestMock).not.toHaveBeenCalledWith('/admin/orders/order-1/cancel', expect.anything());
    await user.click(cancel);
    await waitFor(() => expect(requestMock).toHaveBeenCalledWith('/admin/orders/order-1/cancel', {method: 'POST', body: {reason: 'Customer requested cancellation'}}));
    prompt.mockRestore();
  });
});
