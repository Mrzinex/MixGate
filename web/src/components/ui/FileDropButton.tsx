import React, { useRef, useState } from 'react';
import { UploadSimple } from '../icons';
import { cn } from '../../lib/utils';
import { Button } from './Primitives';

interface FileDropButtonProps {
  accept?: string;
  label: string;
  hint?: string;
  selectedName?: string;
  disabled?: boolean;
  busy?: boolean;
  variant?: 'button' | 'dropzone';
  buttonVariant?: 'primary' | 'secondary' | 'danger' | 'ghost';
  size?: 'sm' | 'md';
  icon?: React.ReactNode;
  className?: string;
  onFileSelect: (file: File | null) => void;
}

export function FileDropButton({
  accept,
  label,
  hint,
  selectedName,
  disabled = false,
  busy = false,
  variant = 'button',
  buttonVariant = 'secondary',
  size = 'sm',
  icon,
  className,
  onFileSelect,
}: FileDropButtonProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [dragging, setDragging] = useState(false);

  const triggerOpen = () => {
    if (disabled || busy) return;
    inputRef.current?.click();
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0] ?? null;
    e.target.value = '';
    onFileSelect(file);
  };

  const handleDrop = (e: React.DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setDragging(false);
    if (disabled || busy) return;
    const file = e.dataTransfer.files?.[0] ?? null;
    if (file) {
      onFileSelect(file);
    }
  };

  const hiddenInput = (
    <input
      ref={inputRef}
      type="file"
      accept={accept}
      disabled={disabled || busy}
      onChange={handleChange}
      className="sr-only"
      tabIndex={-1}
    />
  );

  if (variant === 'dropzone') {
    return (
      <div
        role="button"
        tabIndex={disabled || busy ? -1 : 0}
        onClick={triggerOpen}
        onKeyDown={(e) => {
          if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault();
            triggerOpen();
          }
        }}
        onDragOver={(e) => {
          e.preventDefault();
          if (!disabled && !busy) setDragging(true);
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={handleDrop}
        className={cn(
          'mg-sharp flex cursor-pointer flex-col items-center justify-center gap-1.5 rounded-[8px] border-dashed bg-inset px-4 py-4 text-center transition-colors duration-150',
          dragging ? 'border-accent bg-accent/10' : 'hover:border-hairlineHover hover:bg-subtle/60',
          (disabled || busy) && 'cursor-not-allowed opacity-50',
          className,
        )}
      >
        {hiddenInput}
        <span className="flex h-8 w-8 items-center justify-center rounded-[8px] bg-subtle text-inkSecondary">
          {icon ?? <UploadSimple size={16} />}
        </span>
        <span className="text-xs font-medium text-ink">{label}</span>
        {selectedName ? (
          <span dir="ltr" className="max-w-full truncate font-mono text-[11px] text-accent">
            {selectedName}
          </span>
        ) : (
          hint && <span className="text-[11px] text-inkMuted">{hint}</span>
        )}
      </div>
    );
  }

  return (
    <span className={cn('inline-flex items-center gap-2', className)}>
      {hiddenInput}
      <Button
        type="button"
        variant={buttonVariant}
        size={size}
        disabled={disabled || busy}
        onClick={triggerOpen}
      >
        {icon ?? <UploadSimple size={14} />}
        <span>{label}</span>
      </Button>
      {selectedName && (
        <span dir="ltr" className="max-w-[180px] truncate font-mono text-[11px] text-inkMuted">
          {selectedName}
        </span>
      )}
    </span>
  );
}
