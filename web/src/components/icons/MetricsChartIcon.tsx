import type { IconProps } from './GithubIcon';

export function MetricsChartIcon({ size = 18, className, ...props }: IconProps) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
      className={className}
      {...props}
    >
      <g fill="none" stroke="currentColor" strokeLinejoin="round" strokeLinecap="round" strokeWidth="1.5">
        <path d="M12 21.25C7.64 21.25 5.459 21.25 4.105 19.895C2.75 18.541 2.75 16.36 2.75 12C2.75 7.64 2.75 5.459 4.105 4.105C5.459 2.75 7.64 2.75 12 2.75C16.36 2.75 18.541 2.75 19.895 4.105C21.25 5.459 21.25 7.64 21.25 12C21.25 16.36 21.25 18.541 19.895 19.895C18.541 21.25 16.36 21.25 12 21.25Z" />
        <path d="M7.375 17.55V9.225" />
        <path d="M12 17.55V6.45" />
        <path d="M16.625 17.55V12.925" />
      </g>
    </svg>
  );
}
