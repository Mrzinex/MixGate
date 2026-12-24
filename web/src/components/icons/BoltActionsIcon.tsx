import type { IconProps } from './GithubIcon';

export function BoltActionsIcon({ size = 18, className, ...props }: IconProps) {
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
      <path
        fill="none"
        stroke="currentColor"
        strokeLinejoin="round"
        strokeLinecap="round"
        strokeWidth="1.5"
        d="M8.977 6.238L6.144 10.071C4.956 11.679 4.362 12.483 4.689 13.115C4.695 13.125 4.7 13.136 4.706 13.146C5.053 13.768 6.079 13.768 8.131 13.768C9.272 13.768 9.842 13.768 10.2 14.105L10.218 14.123C10.569 14.466 10.569 15.014 10.569 16.11L10.569 16.396C10.569 19.435 10.569 20.954 11.423 21.216C12.277 21.477 13.192 20.239 15.023 17.762L17.856 13.929C19.044 12.321 19.638 11.518 19.311 10.885C19.305 10.875 19.3 10.864 19.294 10.854C18.947 10.232 17.921 10.232 15.869 10.232C14.728 10.232 14.158 10.232 13.8 9.895L13.782 9.878C13.431 9.534 13.431 8.986 13.431 7.89V7.604C13.431 4.565 13.431 3.046 12.577 2.784C11.723 2.523 10.808 3.761 8.977 6.238Z"
      />
    </svg>
  );
}
