import type { IconProps } from './GithubIcon';

export function CloneIcon({ size = 18, className, ...props }: IconProps) {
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
        <path d="M12 21.25H14.775C17.391 21.25 18.699 21.25 19.512 20.437C20.325 19.624 20.325 18.316 20.325 15.7V11.075C20.325 8.459 20.325 7.151 19.512 6.338C18.699 5.525 17.391 5.525 14.775 5.525H12C9.384 5.525 8.076 5.525 7.263 6.338C6.45 7.151 6.45 8.459 6.45 11.075V15.7C6.45 18.316 6.45 19.624 7.263 20.437C8.076 21.25 9.384 21.25 12 21.25Z" />
        <path d="M6.45 18.475C4.917 18.475 3.675 17.233 3.675 15.7V10.15C3.675 6.662 3.675 4.917 4.759 3.834C5.842 2.75 7.587 2.75 11.075 2.75H14.775C16.308 2.75 17.55 3.992 17.55 5.525" />
      </g>
    </svg>
  );
}
