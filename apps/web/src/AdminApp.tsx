import { useEffect } from 'react';
import { Routes, Route } from 'react-router-dom';
import { AppRouter } from './admin/app/router';
import { AuthProvider } from './admin/core/auth/AuthProvider';
import { LocaleProvider } from './admin/localization/LocaleProvider';
import adminCss from './admin/styles.css?url';

export function AdminApp() {
  useEffect(() => {
    const link = document.createElement('link');
    link.rel = 'stylesheet';
    link.href = adminCss;
    document.head.appendChild(link);
    return () => link.remove();
  }, []);
  return <LocaleProvider><AuthProvider><Routes><Route path="/*" element={<AppRouter />} /></Routes></AuthProvider></LocaleProvider>;
}
