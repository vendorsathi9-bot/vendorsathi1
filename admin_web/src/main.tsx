import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';

import { AppRouter } from './app/router';
import { AuthProvider } from './core/auth/AuthProvider';
import { LocaleProvider } from './localization/LocaleProvider';
import './styles.css';

const container = document.getElementById('root');

if (!container) {
  throw new Error('Root element was not found.');
}

createRoot(container).render(
  <StrictMode>
    <LocaleProvider>
      <AuthProvider>
        <BrowserRouter basename="/admin">
          <AppRouter />
        </BrowserRouter>
      </AuthProvider>
    </LocaleProvider>
  </StrictMode>,
);
