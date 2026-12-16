import { render, type RenderOptions } from '@testing-library/react';
import type { ReactElement, ReactNode } from 'react';
import { MemoryRouter } from 'react-router-dom';

import { AuthProvider } from '../src/core/auth/AuthProvider';
import { LocaleProvider } from '../src/localization/LocaleProvider';

interface ProvidersProps {
  children: ReactNode;
  initialEntries?: string[];
}

export function Providers({ children, initialEntries = ['/'] }: ProvidersProps) {
  return (
    <LocaleProvider>
      <AuthProvider>
        <MemoryRouter basename="/admin" initialEntries={initialEntries}>
          {children}
        </MemoryRouter>
      </AuthProvider>
    </LocaleProvider>
  );
}

export function renderWithProviders(
  ui: ReactElement,
  options?: Omit<RenderOptions, 'wrapper'> & { initialEntries?: string[] },
) {
  const { initialEntries, ...renderOptions } = options || {};
  return render(ui, {
    wrapper: ({ children }) => <Providers initialEntries={initialEntries}>{children}</Providers>,
    ...renderOptions,
  });
}
