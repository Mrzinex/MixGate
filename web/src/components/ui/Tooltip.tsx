import React, { useState } from 'react';
import { cn } from '../../lib/utils';

interface TooltipProps {
  content: React.ReactNode;
  side?: 'top' | 'bottom';
  className?: string;
  children: React.ReactNode;
}

export function Tooltip({ content, side = 'top', className, children }: TooltipProps) {
  const [visible, setVisible] = useState(false);

  if (content === null || content === undefined || content === '') {
    return <>{children}</>;
  }

  return (
    <span
      className={cn('relative inline-flex max-w-full', className)}
      onMouseEnter={() => setVisible(true)}
      onMouseLeave={() => setVisible(false)}
      onFocus={() => setVisible(true)}
      onBlur={() => setVisible(false)}
    >
      {children}
      {visible && (
        <span
          role="tooltip"
          className={cn(
            'mg-sharp pointer-events-none absolute start-1/2 z-[90] w-max max-w-[260px] -translate-x-1/2 rtl:translate-x-1/2 rounded-[6px] bg-elevated px-2 py-1 text-[11px] font-medium leading-snug text-ink shadow-md',
            side === 'top' ? 'bottom-[calc(100%+6px)]' : 'top-[calc(100%+6px)]',
          )}
        >
          {content}
        </span>
      )}
    </span>
  );
}
