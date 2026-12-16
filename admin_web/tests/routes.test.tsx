import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { AppRouter } from '../src/app/router';
import { AuthProvider } from '../src/core/auth/AuthProvider';
import { LocaleProvider } from '../src/localization/LocaleProvider';

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function renderApp(initialEntries: string[]) {
  return render(
    <LocaleProvider>
      <AuthProvider>
        <MemoryRouter initialEntries={initialEntries}>
          <AppRouter />
        </MemoryRouter>
      </AuthProvider>
    </LocaleProvider>,
  );
}

describe('protected routes', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn());
  });

  it('redirects unauthenticated users to login', async () => {
    renderApp(['/vendors']);
    expect(await screen.findByRole('heading', { name: 'Super Admin Sign In', level: 1 })).toBeInTheDocument();
  });

  it('shows forbidden page for authenticated non-super-admin', async () => {
    window.sessionStorage.setItem('vendorsaathi.admin.access_token', 'token');
    const fetchMock = vi.mocked(fetch);
    fetchMock.mockResolvedValueOnce(
      jsonResponse({
        data: {
          user: {
            id: 'u1',
            name: 'Vendor',
            email: 'vendor@example.com',
            email_verified: true,
            roles: ['vendor'],
          },
        },
        meta: { request_id: 'r1', served_at: '2026-01-01T00:00:00Z' },
      }),
    );

    renderApp(['/']);
    expect(await screen.findByRole('heading', { name: 'Access forbidden' })).toBeInTheDocument();
  });

  it('loads overview for super admin and refreshes once on 401', async () => {
    window.sessionStorage.setItem('vendorsaathi.admin.access_token', 'expired-token');
    const fetchMock = vi.mocked(fetch);
    let overviewCalls = 0;

    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method || 'GET').toUpperCase();

      if (url.endsWith('/auth/me')) {
        return jsonResponse({
          data: {
            user: {
              id: 'u1',
              name: 'Admin',
              email: 'admin@example.com',
              email_verified: true,
              roles: ['super_admin'],
            },
          },
          meta: { request_id: 'r1', served_at: '2026-01-01T00:00:00Z' },
        });
      }

      if (url.endsWith('/auth/refresh') && method === 'POST') {
        return jsonResponse({
          data: {
            access_token: 'new-token',
            token_type: 'Bearer',
            expires_in: 900,
            user: {
              id: 'u1',
              name: 'Admin',
              email: 'admin@example.com',
              email_verified: true,
              roles: ['super_admin'],
            },
          },
          meta: { request_id: 'r3', served_at: '2026-01-01T00:00:00Z' },
        });
      }

      if (url.endsWith('/admin/overview')) {
        overviewCalls += 1;
        if (overviewCalls === 1) {
          return jsonResponse(
            {
              error: { code: 'UNAUTHORIZED', message: 'Expired', retryable: false },
              meta: { request_id: 'r2', served_at: '2026-01-01T00:00:00Z' },
            },
            401,
          );
        }
        return jsonResponse({
          data: {
            users_by_role: { customer: 2, vendor: 3, delivery_agent: 4, super_admin: 1 },
            total_users: 10,
            active_sessions: 5,
          },
          meta: { request_id: 'r4', served_at: '2026-01-01T00:00:00Z' },
        });
      }

      return jsonResponse({ error: { code: 'NOT_FOUND', message: 'Not found', retryable: false }, meta: {} }, 404);
    });

    renderApp(['/']);

    await screen.findByText('Total users');
    await waitFor(() => expect(screen.getByText('10')).toBeInTheDocument());
    expect(fetchMock.mock.calls.some(([url]) => String(url).endsWith('/auth/refresh'))).toBe(true);
    expect(overviewCalls).toBeGreaterThanOrEqual(2);
  });
});
