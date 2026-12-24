import type { IconProps } from './GithubIcon';

export function ConfigCodeIcon({ size = 18, className, ...props }: IconProps) {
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
        <path d="M15.238 9.225L15.396 9.384C16.63 10.617 17.246 11.234 17.246 12C17.246 12.766 16.63 13.383 15.396 14.616L15.238 14.775" />
        <path d="M13.197 7.533L12 12L10.803 16.467" />
        <path d="M8.762 9.225L8.604 9.384C7.37 10.617 6.754 11.234 6.754 12C6.754 12.766 7.37 13.383 8.604 14.616L8.762 14.775" />
        <path d="M12 21.25C7.64 21.25 5.459 21.25 4.105 19.895C2.75 18.541 2.75 16.36 2.75 12C2.75 7.64 2.75 5.459 4.105 4.105C5.459 2.75 7.64 2.75 12 2.75C16.36 2.75 18.541 2.75 19.895 4.105C21.25 5.459 21.25 7.64 21.25 12C21.25 16.36 21.25 18.541 19.895 19.895C18.541 21.25 16.36 21.25 12 21.25Z" />
      </g>
    </svg>
  );
}
