import type { ComponentType, SVGProps } from 'react';
import { cn } from '../../lib/utils';

export interface IconProps extends SVGProps<SVGSVGElement> {
  size?: number | string;
  mirrored?: boolean;
}

export type Icon = ComponentType<IconProps>;

export function GithubIcon({ size = 18, mirrored = false, className, ...props }: IconProps) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
      className={cn('shrink-0', mirrored && 'scale-x-[-1]', className)}
      {...props}
    >
      <path
        fill="currentColor"
        d="M5 2h4v2H7v2H5zm0 10H3V6h2zm2 2H5v-2h2zm2 2v-2H7v2H3v-2H1v2h2v2h4v4h2v-4h2v-2zm0 0v2H7v-2zm6-12v2H9V4zm4 2h-2V4h-2V2h4zm0 6V6h2v6zm-2 2v-2h2v2zm-2 2v-2h2v2zm0 2h-2v-2h2zm0 0h2v4h-2z"
      />
    </svg>
  );
}
