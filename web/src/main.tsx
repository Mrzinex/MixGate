import React from 'react';
import ReactDOM from 'react-dom/client';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nProvider } from './i18n/I18nContext';
import { ThemeProvider } from './theme/ThemeContext';
import App from './App';
import { getBasePath } from './lib/basePath';
import './index.css';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      staleTime: 10000,
    },
  },
});

if (import.meta.env.PROD && 'serviceWorker' in navigator) {
  const basePath = getBasePath();
  void navigator.serviceWorker
    .register(`${basePath}/sw.js`, { scope: `${basePath}/` })
    .catch((error: unknown) => console.error('Unable to register MixGate service worker:', error));
}

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <ThemeProvider>
      <I18nProvider>
        <QueryClientProvider client={queryClient}>
          <App />
        </QueryClientProvider>
      </I18nProvider>
    </ThemeProvider>
  </React.StrictMode>,
);
