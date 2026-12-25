import { useId } from 'react';
import { cn } from '../lib/utils';

export interface MixGateLogoProps {
  size?: number;
  className?: string;
}

export function MixGateLogo({ size, className }: MixGateLogoProps) {
  const gradId = useId();

  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 64 64"
      fill="none"
      width={size}
      height={size}
      aria-hidden="true"
      className={cn('shrink-0', className)}
    >
      <defs>
        <linearGradient id={gradId} x1="6" y1="32" x2="58" y2="32" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#3B82F6" />
          <stop offset="50%" stopColor="#6366F1" />
          <stop offset="100%" stopColor="#8B5CF6" />
        </linearGradient>
      </defs>
      <path
        d="M 24 19 L 24 14.5 L 8 9 L 8 55 L 24 49.5 L 24 45"
        stroke={`url(#${gradId})`}
        strokeWidth="4.2"
        strokeLinecap="round"
        strokeLinejoin="round"
        fill="none"
      />
      <path
        d="M 40 19 L 40 14.5 L 56 9 L 56 55 L 40 49.5 L 40 45"
        stroke={`url(#${gradId})`}
        strokeWidth="4.2"
        strokeLinecap="round"
        strokeLinejoin="round"
        fill="none"
      />
      <path
        d="M 32 19 L 43.3 25.5 L 43.3 38.5 L 32 45 L 20.7 38.5 L 20.7 25.5 Z"
        stroke={`url(#${gradId})`}
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        fill="none"
      />
      <path
        d="M 32 19 L 32 45 M 20.7 25.5 L 43.3 38.5 M 43.3 25.5 L 20.7 38.5"
        stroke={`url(#${gradId})`}
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        fill="none"
      />
      <circle cx="32" cy="19" r="2.4" fill={`url(#${gradId})`} />
      <circle cx="43.3" cy="25.5" r="2.4" fill={`url(#${gradId})`} />
      <circle cx="43.3" cy="38.5" r="2.4" fill={`url(#${gradId})`} />
      <circle cx="32" cy="45" r="2.4" fill={`url(#${gradId})`} />
      <circle cx="20.7" cy="38.5" r="2.4" fill={`url(#${gradId})`} />
      <circle cx="20.7" cy="25.5" r="2.4" fill={`url(#${gradId})`} />
      <circle cx="32" cy="32" r="2.8" fill={`url(#${gradId})`} />
    </svg>
  );
}
