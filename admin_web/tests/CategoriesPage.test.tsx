import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { CategoriesPage, type Category } from '../src/features/catalogue/CategoriesPage';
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

const category: Category = {
  id: 'cat-1',
  name: 'Fresh Produce',
  slug: 'fresh-produce',
  description: null,
  active: true,
  sort_order: 1,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-02T00:00:00Z',
};

function listResponse(items: unknown[]) {
  return { data: { categories: items }, meta: META };
}

function categoryResponse(value: unknown) {
  return { data: { category: value }, meta: META };
}

interface RequestOptions {
  method?: string;
  body?: unknown;
}

function mockRequest(initialCategories: Category[] = [category]) {
  let categories = [...initialCategories];

  requestMock.mockImplementation(async (path: string, options?: RequestOptions) => {
    const method = (options?.method ?? 'GET').toUpperCase();

    if (path === '/admin/categories' && method === 'GET') {
      return listResponse(categories);
    }

    if (path === '/admin/categories' && method === 'POST') {
      const body = options?.body as Pick<Category, 'name' | 'slug' | 'sort_order'> & {
        description?: string;
      };
      const created: Category = {
        ...category,
        id: 'cat-new',
        name: body.name,
        slug: body.slug,
        description: body.description ?? null,
        sort_order: body.sort_order,
      };
      categories = [...categories, created];
      return categoryResponse(created);
    }

    const match = path.match(/^\/admin\/categories\/([^/]+)$/);
    if (match) {
      const id = decodeURIComponent(match[1]);

      if (method === 'PATCH') {
        let updated: Category | undefined;
        categories = categories.map((item) => {
          if (item.id !== id) return item;
          updated = { ...item, ...(options?.body as Partial<Category>) };
          return updated;
        });
        return categoryResponse(updated ?? category);
      }

      if (method === 'DELETE') {
        let deactivated: Category | undefined;
        categories = categories.map((item) => {
          if (item.id !== id) return item;
          deactivated = { ...item, active: false };
          return deactivated;
        });
        return categoryResponse(deactivated ?? category);
      }
    }

    throw new Error(`Unexpected request ${method} ${path}`);
  });

  return { getCategories: () => categories };
}

function renderPage() {
  return render(
    <LocaleProvider>
      <CategoriesPage />
    </LocaleProvider>,
  );
}

function writeCalls() {
  return requestMock.mock.calls.filter(([, options]) => {
    const method = String((options as RequestOptions | undefined)?.method ?? 'GET').toUpperCase();
    return method === 'POST' || method === 'PATCH' || method === 'DELETE';
  });
}

describe('CategoriesPage', () => {
  beforeEach(() => {
    requestMock.mockReset();
    mockRequest();
  });

  it('loads categories from the real API path', async () => {
    renderPage();

    expect(await screen.findByText('Fresh Produce')).toBeInTheDocument();
    expect(screen.getByText('fresh-produce')).toBeInTheDocument();
    expect(screen.getByText('Active')).toBeInTheDocument();
    expect(requestMock).toHaveBeenCalledWith('/admin/categories');
  });

  it('shows a load error and retries against the real API', async () => {
    const user = userEvent.setup();
    requestMock.mockImplementationOnce(() => Promise.reject(new Error('offline')));
    renderPage();

    expect(await screen.findByRole('alert')).toHaveTextContent('Unable to load categories');
    await user.click(screen.getByRole('button', { name: 'Retry' }));

    expect(await screen.findByText('Fresh Produce')).toBeInTheDocument();
    expect(requestMock.mock.calls.filter(([path]) => path === '/admin/categories')).toHaveLength(2);
  });

  it('blocks invalid name, slug and sort order before any write request', async () => {
    const user = userEvent.setup();
    renderPage();
    await screen.findByText('Fresh Produce');

    await user.clear(screen.getByLabelText('Name'));
    await user.type(screen.getByLabelText('Name'), '   ');
    await user.clear(screen.getByLabelText('Slug'));
    await user.type(screen.getByLabelText('Slug'), 'Bad Slug');
    await user.clear(screen.getByLabelText('Sort order'));
    await user.type(screen.getByLabelText('Sort order'), '-1');
    await user.click(screen.getByRole('button', { name: 'Save category' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Check the highlighted fields and try again.',
    );
    expect(
      screen.getByText('Enter a category name (1–120 characters).'),
    ).toBeInTheDocument();
    expect(
      screen.getByText('Slug may contain lowercase letters, digits and single hyphens only.'),
    ).toBeInTheDocument();
    expect(screen.getByText('Sort order must be zero or greater.')).toBeInTheDocument();
    expect(screen.getByLabelText('Name')).toHaveAttribute('aria-invalid', 'true');
    expect(screen.getByLabelText('Slug')).toHaveAttribute('aria-invalid', 'true');
    expect(screen.getByLabelText('Sort order')).toHaveAttribute('aria-invalid', 'true');
    expect(writeCalls()).toHaveLength(0);
  });

  it('creates a category with the validated body and reloads the list', async () => {
    const user = userEvent.setup();
    renderPage();
    await screen.findByText('Fresh Produce');

    await user.type(screen.getByLabelText('Name'), 'Dairy');
    await user.type(screen.getByLabelText('Slug'), 'dairy');
    await user.type(screen.getByLabelText('Description (optional)'), 'Milk and curd');
    await user.clear(screen.getByLabelText('Sort order'));
    await user.type(screen.getByLabelText('Sort order'), '2');
    await user.click(screen.getByRole('button', { name: 'Save category' }));

    await waitFor(() =>
      expect(requestMock).toHaveBeenCalledWith('/admin/categories', {
        method: 'POST',
        body: {
          name: 'Dairy',
          slug: 'dairy',
          description: 'Milk and curd',
          sort_order: 2,
        },
      }),
    );
    expect(await screen.findByText('Category created.')).toBeInTheDocument();
    expect(await screen.findByText('Dairy')).toBeInTheDocument();
  });

  it('patches the selected category without creating a duplicate', async () => {
    const user = userEvent.setup();
    renderPage();
    await screen.findByText('Fresh Produce');

    const row = screen.getByText('Fresh Produce').closest('li')!;
    await user.click(within(row).getByRole('button', { name: 'Edit: Fresh Produce' }));
    expect(screen.getByLabelText('Name')).toHaveValue('Fresh Produce');
    expect(screen.getByLabelText('Slug')).toHaveValue('fresh-produce');

    await user.clear(screen.getByLabelText('Name'));
    await user.type(screen.getByLabelText('Name'), 'Fresh Vegetables');
    await user.click(screen.getByRole('button', { name: 'Save category' }));

    await waitFor(() =>
      expect(requestMock).toHaveBeenCalledWith('/admin/categories/cat-1', {
        method: 'PATCH',
        body: {
          name: 'Fresh Vegetables',
          slug: 'fresh-produce',
          description: null,
          sort_order: 1,
        },
      }),
    );
    expect(writeCalls().some(([, options]) => (options as RequestOptions).method === 'POST')).toBe(
      false,
    );
    expect(await screen.findByText('Category updated.')).toBeInTheDocument();
    expect(await screen.findByText('Fresh Vegetables')).toBeInTheDocument();
  });

  it('does not delete when the deactivate confirmation is declined', async () => {
    const user = userEvent.setup();
    const confirmSpy = vi.spyOn(window, 'confirm').mockReturnValue(false);
    renderPage();
    await screen.findByText('Fresh Produce');

    const row = screen.getByText('Fresh Produce').closest('li')!;
    await user.click(within(row).getByRole('button', { name: 'Deactivate: Fresh Produce' }));

    expect(confirmSpy).toHaveBeenCalledWith(
      'Deactivate this category? Existing products remain but cannot be newly ordered.',
    );
    expect(writeCalls()).toHaveLength(0);
    expect(screen.getByText('Fresh Produce')).toBeInTheDocument();
  });

  it('deletes only after confirmation and disables deactivation for inactive rows', async () => {
    const user = userEvent.setup();
    const confirmSpy = vi.spyOn(window, 'confirm').mockReturnValue(true);
    renderPage();
    await screen.findByText('Fresh Produce');

    const row = screen.getByText('Fresh Produce').closest('li')!;
    await user.click(within(row).getByRole('button', { name: 'Deactivate: Fresh Produce' }));

    expect(confirmSpy).toHaveBeenCalledTimes(1);
    await waitFor(() =>
      expect(requestMock).toHaveBeenCalledWith('/admin/categories/cat-1', { method: 'DELETE' }),
    );
    expect(await screen.findByText('Category deactivated.')).toBeInTheDocument();

    const inactiveRow = (await screen.findByText('Fresh Produce')).closest('li')!;
    expect(within(inactiveRow).getByText('Inactive')).toBeInTheDocument();
    expect(
      within(inactiveRow).getByRole('button', { name: 'Deactivate: Fresh Produce' }),
    ).toBeDisabled();
  });

  it('reports a malformed categories response without inventing rows', async () => {
    requestMock.mockImplementation(async () => listResponse([{ id: 'broken' }]));
    renderPage();

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The API returned an unexpected category response.',
    );
    expect(screen.queryByText('Fresh Produce')).not.toBeInTheDocument();
    expect(requestMock).toHaveBeenCalledWith('/admin/categories');
  });
});
