import { Navigate, Outlet, Route, Routes, useLocation } from 'react-router-dom';

import { AdminLayout } from '../components/layout/AdminLayout';
import { useAuth } from '../core/auth/AuthProvider';
import { useLocale } from '../localization/LocaleProvider';
import { LoginPage } from '../features/auth/LoginPage';
import { CategoriesPage } from '../features/catalogue/CategoriesPage';
import { OverviewPage } from '../features/overview/OverviewPage';
import {
  AgentApplicationsPage,
  VendorApplicationsPage,
} from '../features/onboarding/ApplicationsPage';
import { ModulePage } from '../features/placeholder/ModulePage';
import { OrdersPage, AuditPage } from '../features/operations/OperationsPages';
import { CustomersPage } from '../features/customers/CustomersPage';
import { ProductsPage } from '../features/products/ProductsPage';
import { DeliverySettingsPage } from '../features/settings/DeliverySettingsPage';
import { FinancePage } from '../features/finance/FinancePage';
import { DeliveriesPage } from '../features/deliveries/DeliveriesPage';
import { ReviewsPage } from '../features/reviews/ReviewsPage';
import type { TranslationKey } from '../localization/translations';

function FullPageLoading() {
  const { t } = useLocale();
  return (
    <div className="flex min-h-screen items-center justify-center bg-brand-cream text-brand-brown">
      <div className="card-surface px-6 py-4 text-sm font-medium" role="status" aria-live="polite">
        {t('app.loading')}
      </div>
    </div>
  );
}

function ProtectedAdminRoute() {
  const { isLoading, user, isSuperAdmin } = useAuth();
  const location = useLocation();

  if (isLoading) return <FullPageLoading />;

  if (!user) {
    return <Navigate to="/admin/login" replace state={{ from: location.pathname + location.search }} />;
  }

  if (!isSuperAdmin) {
    return <ForbiddenPage />;
  }

  return <Outlet />;
}

function PublicOnlyRoute() {
  const { isLoading, user, isSuperAdmin } = useAuth();
  if (isLoading) return <FullPageLoading />;
  if (user && isSuperAdmin) return <Navigate to="/admin" replace />;
  if (user && !isSuperAdmin) return <ForbiddenPage />;
  return <Outlet />;
}

function ForbiddenPage() {
  const { t } = useLocale();
  const { logout } = useAuth();
  return (
    <main className="flex min-h-screen items-center justify-center bg-brand-cream px-4 py-12">
      <div className="card-surface w-full max-w-lg p-8 text-center">
        <p className="text-sm font-semibold uppercase tracking-[0.2em] text-brand-brown">403</p>
        <h1 className="mt-3 text-3xl font-semibold text-brand-espresso">{t('forbidden.title')}</h1>
        <p className="mt-4 text-sm leading-6 text-brand-brown">{t('forbidden.body')}</p>
        <button
          type="button"
          onClick={() => void logout()}
          className="mt-6 inline-flex rounded-full bg-brand-yellow px-5 py-3 text-sm font-semibold text-brand-espresso transition hover:bg-brand-yellow-dark"
        >
          {t('forbidden.action')}
        </button>
      </div>
    </main>
  );
}

const placeholderRoutes: Array<{ path: string; key: TranslationKey }> = [
];

export function AppRouter() {
  return (
    <Routes>
      <Route element={<PublicOnlyRoute />}>
        <Route path="login" element={<LoginPage />} />
      </Route>

      <Route element={<ProtectedAdminRoute />}>
        <Route element={<AdminLayout />}>
          <Route index element={<OverviewPage />} />
          <Route path="vendors" element={<VendorApplicationsPage />} />
          <Route path="agents" element={<AgentApplicationsPage />} />
          <Route path="categories" element={<CategoriesPage />} />
          <Route path="settings" element={<DeliverySettingsPage />} />
          <Route path="finance" element={<FinancePage />} />
          <Route path="deliveries" element={<DeliveriesPage />} />
          <Route path="reviews" element={<ReviewsPage />} />
          <Route path="orders" element={<OrdersPage />} />
          <Route path="customers" element={<CustomersPage />} />
          <Route path="products" element={<ProductsPage />} />
          <Route path="audit" element={<AuditPage />} />
          {placeholderRoutes.map((route) => (
            <Route
              key={route.path}
              path={route.path}
              element={<ModulePage titleKey={route.key} />}
            />
          ))}
        </Route>
      </Route>

      <Route path="*" element={<Navigate to="/admin" replace />} />
    </Routes>
  );
}
