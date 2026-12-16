import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { ApiError } from '../src/core/api/client';
import { ApplicationsPage } from '../src/features/onboarding/ApplicationsPage';
import { LocaleProvider } from '../src/localization/LocaleProvider';

const { requestMock } = vi.hoisted(() => ({ requestMock: vi.fn() }));

vi.mock('../src/core/auth/AuthProvider', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../src/core/auth/AuthProvider')>();
  return {
    ...actual,
    useAuth: () => ({
      user: {
        id: 'admin-1',
        name: 'Admin',
        email: 'admin@example.com',
        email_verified: true,
        roles: ['super_admin'],
      },
      accessToken: 'token',
      isLoading: false,
      isSuperAdmin: true,
      login: vi.fn(),
      logout: vi.fn(),
      refreshSession: vi.fn(),
      request: requestMock,
    }),
  };
});

const META = { request_id: 'r1', served_at: '2026-01-01T00:00:00Z' };

const vendor = {
  id: 'v-1',
  owner_user_id: 'u-1',
  business_name: 'Sunrise Grocery',
  owner_name: 'Anita Rao',
  phone: '+919900000001',
  email: 'anita@example.com',
  business_address: '12 MG Road, Bengaluru',
  latitude: 12.97,
  longitude: 77.59,
  approval_status: 'pending_review',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-02T00:00:00Z',
};

const vendorDetail = {
  ...vendor,
  approved_by: null,
  approved_at: null,
  rejected_at: null,
  rejection_reason: null,
  suspended_at: null,
  online_status: 'offline',
  delivery_enabled: true,
  pickup_enabled: false,
};

const agentDetail = {
  id: 'a-1',
  user_id: 'u-2',
  name: 'Ravi Kumar',
  phone: '+919900000002',
  address: '4 Church Street, Bengaluru',
  licence_number: 'DL-2026-001',
  licence_document_key: 'licences/a-1.pdf',
  approval_status: 'approved',
  created_at: '2026-01-03T00:00:00Z',
  updated_at: '2026-01-04T00:00:00Z',
  approved_by: 'admin-1',
  approved_at: '2026-01-04T00:00:00Z',
  rejected_at: null,
  rejection_reason: null,
  suspended_at: null,
  availability_status: 'available',
  active_delivery_count: 3,
  licence_download_available: true,
};

function listResponse(items: unknown[]) {
  return {
    data: items,
    meta: {
      ...META,
      pagination: { limit: 20, next_cursor: null, has_more: false },
    },
  };
}

function detailResponse(application: unknown) {
  return { data: { application }, meta: META };
}

interface MockApi {
  list?: () => Promise<unknown>;
  detail?: () => Promise<unknown>;
  action?: (name: string) => Promise<unknown>;
}

function mockRequest({ list, detail, action }: MockApi = {}) {
  requestMock.mockImplementation(async (path: string) => {
    if (path.startsWith('/admin/vendors?') || path.startsWith('/admin/agents?')) {
      return list ? list() : Promise.resolve(listResponse([vendor]));
    }
    const actionMatch = path.match(/^\/admin\/(?:vendors|agents)\/[^/]+\/(approve|reject|suspend|reactivate)$/);
    if (actionMatch) return action ? action(actionMatch[1]) : Promise.resolve(detailResponse(vendorDetail));
    return detail ? detail() : Promise.resolve(detailResponse(vendorDetail));
  });
}

function renderPage(kind: 'vendors' | 'agents' = 'vendors') {
  return render(
    <LocaleProvider>
      <ApplicationsPage kind={kind} />
    </LocaleProvider>,
  );
}

describe('ApplicationsPage', () => {
  beforeEach(() => {
    requestMock.mockReset();
    mockRequest();
  });

  it('renders applications returned by the real request path', async () => {
    renderPage();

    const row = await screen.findByRole('button', { name: /Sunrise Grocery/ });
    expect(row).toBeInTheDocument();
    expect(screen.getByText('Anita Rao')).toBeInTheDocument();
    expect(requestMock).toHaveBeenCalledWith('/admin/vendors?status=pending_review&limit=20');
  });

  it('requests a new list with the selected status in the query string', async () => {
    const user = userEvent.setup();
    renderPage();

    await screen.findByRole('button', { name: /Sunrise Grocery/ });
    await user.selectOptions(screen.getByLabelText('Status filter'), 'approved');

    await waitFor(() =>
      expect(requestMock).toHaveBeenCalledWith('/admin/vendors?status=approved&limit=20'),
    );
  });

  it('shows an empty state without fabricating applications', async () => {
    mockRequest({ list: () => Promise.resolve(listResponse([])) });
    renderPage();

    expect(await screen.findByText('No applications in this status')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Sunrise Grocery/ })).not.toBeInTheDocument();
  });

  it('shows an error state and retries successfully', async () => {
    const user = userEvent.setup();
    requestMock.mockImplementationOnce(() => Promise.reject(new Error('offline')));
    renderPage();

    expect(await screen.findByRole('alert')).toHaveTextContent('Unable to load applications');
    await user.click(screen.getByRole('button', { name: 'Retry' }));

    expect(await screen.findByRole('button', { name: /Sunrise Grocery/ })).toBeInTheDocument();
    expect(requestMock.mock.calls.filter(([path]) => String(path).startsWith('/admin/vendors?'))).toHaveLength(2);
  });

  it('keeps reject disabled until a reason is entered, then posts the reason', async () => {
    const user = userEvent.setup();
    renderPage();

    await user.click(await screen.findByRole('button', { name: /Sunrise Grocery/ }));
    const rejectButton = await screen.findByRole('button', { name: 'Reject' });
    expect(rejectButton).toBeDisabled();

    await user.type(screen.getByLabelText('Reason for rejection'), 'Licence documents missing');
    expect(rejectButton).toBeEnabled();

    await user.click(rejectButton);
    await waitFor(() =>
      expect(requestMock).toHaveBeenCalledWith('/admin/vendors/v-1/reject', {
        method: 'POST',
        body: { reason: 'Licence documents missing' },
      }),
    );
  });

  it('shows a non-misleading message when an action conflicts (409)', async () => {
    const user = userEvent.setup();
    mockRequest({
      action: () =>
        Promise.reject(
          new ApiError(409, {
            error: {
              code: 'RESOURCE_CONFLICT',
              message: 'Application is not pending review',
            },
            meta: META,
          }),
        ),
    });
    renderPage();

    await user.click(await screen.findByRole('button', { name: /Sunrise Grocery/ }));
    await user.type(await screen.findByLabelText('Reason for rejection'), 'Duplicate application');
    await user.click(screen.getByRole('button', { name: 'Reject' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('Its status has not changed');
    expect(screen.queryByText('Application updated successfully.')).not.toBeInTheDocument();
  });

  it('refreshes both the list and the detail after a successful action', async () => {
    const user = userEvent.setup();
    let currentDetail = vendorDetail;
    mockRequest({
      detail: () => Promise.resolve(detailResponse(currentDetail)),
      action: () => {
        currentDetail = { ...vendorDetail, approval_status: 'approved' };
        return Promise.resolve(detailResponse(currentDetail));
      },
    });
    renderPage();

    await user.click(await screen.findByRole('button', { name: /Sunrise Grocery/ }));
    await screen.findByRole('button', { name: 'Approve' });
    const listCallsBefore = requestMock.mock.calls.filter(([path]) => String(path).startsWith('/admin/vendors?')).length;
    const detailCallsBefore = requestMock.mock.calls.filter(([path]) => path === '/admin/vendors/v-1').length;

    await user.click(screen.getByRole('button', { name: 'Approve' }));
    expect(await screen.findByText('Application updated successfully.')).toBeInTheDocument();

    await waitFor(() => {
      const listCallsAfter = requestMock.mock.calls.filter(([path]) => String(path).startsWith('/admin/vendors?')).length;
      const detailCallsAfter = requestMock.mock.calls.filter(([path]) => path === '/admin/vendors/v-1').length;
      expect(listCallsAfter).toBe(listCallsBefore + 1);
      expect(detailCallsAfter).toBe(detailCallsBefore + 1);
    });
  });

  it('uses the agents endpoints and only enables transitions valid for an approved agent', async () => {
    mockRequest({
      list: () => Promise.resolve(listResponse([{ ...agentDetail }])),
      detail: () => Promise.resolve(detailResponse(agentDetail)),
    });
    renderPage('agents');

    await screen.findByRole('button', { name: /Ravi Kumar/ });
    expect(requestMock).toHaveBeenCalledWith('/admin/agents?status=pending_review&limit=20');

    await userEvent.setup().click(screen.getByRole('button', { name: /Ravi Kumar/ }));
    expect(await screen.findByRole('button', { name: 'Suspend' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Approve' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Reactivate' })).toBeDisabled();
  });
});
