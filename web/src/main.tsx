import React from 'react';
import ReactDOM from 'react-dom/client';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { I18nProvider } from './i18n/I18nContext';
import { ThemeProvider } from './theme/ThemeContext';
import App from './App';
import { getBasePath } from './lib/basePath';
import './index.css';

const basePath = getBasePath();
const manifestLink = document.createElement('link');
manifestLink.rel = 'manifest';
manifestLink.href = `${basePath}/manifest.webmanifest`;
document.head.append(manifestLink);

if ('serviceWorker' in navigator && window.isSecureContext) {
  navigator.serviceWorker
    .register(`${basePath}/service-worker.js`, { scope: `${basePath}/` })
    .catch((error: unknown) => console.error('Failed to register MixGate service worker', error));
}

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      staleTime: 10000,
    },
  },
});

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
