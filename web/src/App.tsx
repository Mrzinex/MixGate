import React, { lazy, Suspense } from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from './lib/api';
import { getBasePath } from './lib/basePath';
import { useI18n } from './i18n/I18nContext';
import { canAccessSection, getFirstPermittedPath, type SectionKey } from './lib/permissions';
import type { Admin } from './types';
import { Layout } from './components/Layout';
import { ToastHost } from './components/ui/ToastHost';

const LoginPage = lazy(() => import('./pages/LoginPage').then((module) => ({ default: module.LoginPage })));
const InfoPage = lazy(() => import('./pages/InfoPage').then((module) => ({ default: module.InfoPage })));
const NodesPage = lazy(() => import('./pages/NodesPage').then((module) => ({ default: module.NodesPage })));
const TunnelsPage = lazy(() => import('./pages/TunnelsPage').then((module) => ({ default: module.TunnelsPage })));
const InboundsPage = lazy(() => import('./pages/InboundsPage').then((module) => ({ default: module.InboundsPage })));
const HostsPage = lazy(() => import('./pages/HostsPage').then((module) => ({ default: module.HostsPage })));
const ClientsPage = lazy(() => import('./pages/ClientsPage').then((module) => ({ default: module.ClientsPage })));
const AdminsPage = lazy(() => import('./pages/AdminsPage').then((module) => ({ default: module.AdminsPage })));
const OutboundsPage = lazy(() => import('./pages/OutboundsPage').then((module) => ({ default: module.OutboundsPage })));
const RoutingPage = lazy(() => import('./pages/RoutingPage').then((module) => ({ default: module.RoutingPage })));
const MigrationPage = lazy(() => import('./pages/MigrationPage').then((module) => ({ default: module.MigrationPage })));
const SettingsPage = lazy(() => import('./pages/SettingsPage').then((module) => ({ default: module.SettingsPage })));
const ApiDocsPage = lazy(() => import('./pages/ApiDocsPage').then((module) => ({ default: module.ApiDocsPage })));

function PermissionGuard({
  admin,
  section,
  children,
}: {
  admin: Admin;
  section: SectionKey;
  children: React.ReactElement;
}) {
  if (!canAccessSection(admin, section)) {
    return <Navigate to={getFirstPermittedPath(admin)} replace />;
  }
  return children;
}

export function App() {
  const { t } = useI18n();
  const queryClient = useQueryClient();
  const meQuery = useQuery({
    queryKey: ['me'],
    queryFn: api.me,
    retry: false,
  });

  const handleLogout = async () => {
    try {
      await api.logout();
    } finally {
      queryClient.clear();
      queryClient.invalidateQueries({ queryKey: ['me'] });
    }
  };

  if (meQuery.isLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-canvas text-sm text-inkMuted">
        {t.loading}
      </div>
    );
  }

  const currentAdmin = meQuery.data?.admin ?? null;

  return (
    <BrowserRouter basename={getBasePath() || '/'}>
      {!currentAdmin ? (
        <Suspense fallback={<div className="flex min-h-screen items-center justify-center bg-canvas text-sm text-inkMuted">{t.loading}</div>}>
          <LoginPage
            onSuccess={() => {
              queryClient.invalidateQueries({ queryKey: ['me'] });
            }}
          />
        </Suspense>
      ) : (
        <Layout admin={currentAdmin} onLogout={handleLogout}>
          <Suspense fallback={<div className="flex min-h-[50vh] items-center justify-center text-sm text-inkMuted">{t.loading}</div>}>
            <Routes>
            <Route
              path="/"
              element={
                <PermissionGuard admin={currentAdmin} section="info">
                  <InfoPage currentAdmin={currentAdmin} />
                </PermissionGuard>
              }
            />
            <Route
              path="/inbounds"
              element={
                <PermissionGuard admin={currentAdmin} section="inbound">
                  <InboundsPage currentAdmin={currentAdmin} />
                </PermissionGuard>
              }
            />
            <Route
              path="/hosts"
              element={
                <PermissionGuard admin={currentAdmin} section="hosts">
                  <HostsPage currentAdmin={currentAdmin} />
                </PermissionGuard>
              }
            />
            <Route
              path="/clients"
              element={
                <PermissionGuard admin={currentAdmin} section="client">
                  <ClientsPage currentAdmin={currentAdmin} />
                </PermissionGuard>
              }
            />
            <Route
              path="/admins"
              element={
                <PermissionGuard admin={currentAdmin} section="admins">
                  <AdminsPage currentAdmin={currentAdmin} />
                </PermissionGuard>
              }
            />
            <Route
              path="/outbounds"
              element={
                <PermissionGuard admin={currentAdmin} section="outbound">
                  <OutboundsPage currentAdmin={currentAdmin} />
                </PermissionGuard>
              }
            />
            <Route
              path="/routing"
              element={
                <PermissionGuard admin={currentAdmin} section="routing">
                  <RoutingPage currentAdmin={currentAdmin} />
                </PermissionGuard>
              }
            />
            <Route
              path="/tunnels"
              element={
                <PermissionGuard admin={currentAdmin} section="tunnels">
                  <TunnelsPage />
                </PermissionGuard>
              }
            />
            <Route
              path="/nodes"
              element={
                <PermissionGuard admin={currentAdmin} section="nodes">
                  <NodesPage />
                </PermissionGuard>
              }
            />
            <Route
              path="/migration"
              element={
                <PermissionGuard admin={currentAdmin} section="migration">
                  <MigrationPage />
                </PermissionGuard>
              }
            />
            <Route
              path="/settings"
              element={
                <PermissionGuard admin={currentAdmin} section="settings">
                  <SettingsPage
                    currentAdmin={currentAdmin}
                    onAdminUpdated={() => queryClient.invalidateQueries({ queryKey: ['me'] })}
                  />
                </PermissionGuard>
              }
            />
            <Route
              path="/api-docs"
              element={
                <PermissionGuard admin={currentAdmin} section="docs">
                  <ApiDocsPage />
                </PermissionGuard>
              }
            />
            <Route path="*" element={<Navigate to={getFirstPermittedPath(currentAdmin)} replace />} />
            </Routes>
          </Suspense>
        </Layout>
      )}
      <ToastHost />
    </BrowserRouter>
  );
}

export default App;
