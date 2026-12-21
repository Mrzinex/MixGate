import { useEffect, useRef, useState } from 'react';
import { Check } from '@phosphor-icons/react';
import { subscribeCopyToast } from '../../lib/clipboard';
import { useI18n } from '../../i18n/I18nContext';

export function ToastHost() {
  const { t } = useI18n();
  const [message, setMessage] = useState<string | null>(null);
  const timerRef = useRef<number | null>(null);

  useEffect(() => {
    return subscribeCopyToast((customMsg) => {
      setMessage(customMsg || t.copied);
      if (timerRef.current !== null) {
        window.clearTimeout(timerRef.current);
      }
      timerRef.current = window.setTimeout(() => {
        setMessage(null);
        timerRef.current = null;
      }, 2000);
    });
  }, [t.copied]);

  if (!message) {
    return null;
  }

  return (
    <div
      role="status"
      aria-live="polite"
      className="mg-glass pointer-events-none fixed bottom-4 end-4 z-[100] flex items-center gap-2 rounded-[14px] px-3.5 py-2 text-xs font-medium text-ink"
    >
      <Check size={14} weight="bold" className="text-accent" />
      <span>{message}</span>
    </div>
  );
}
