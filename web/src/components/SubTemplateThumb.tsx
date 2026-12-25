import type { SubTheme } from '../types';
import { cn } from '../lib/utils';

interface Props {
  template: SubTheme;
  className?: string;
}

const Bar = ({ className }: { className: string }) => (
  <span className={cn('block rounded-full', className)} />
);

function Bento() {
  return (
    <div className="grid h-full grid-cols-6 grid-rows-3 gap-1 bg-[#F3F4F7] p-1.5">
      <div className="col-span-4 row-span-2 flex items-center justify-between rounded-[5px] border border-[#E3E6EC] bg-white p-1.5">
        <div className="space-y-1">
          <Bar className="h-1 w-8 bg-[#15171C]" />
          <Bar className="h-1 w-5 bg-[#3B5BDB]/50" />
        </div>
        <svg viewBox="0 0 40 40" className="h-9 w-9 -rotate-[225deg]">
          <circle cx="20" cy="20" r="15" fill="none" stroke="#E6E9EF" strokeWidth="4" strokeDasharray="70 94" strokeLinecap="round" />
          <circle cx="20" cy="20" r="15" fill="none" stroke="#3B5BDB" strokeWidth="4" strokeDasharray="42 94" strokeLinecap="round" />
        </svg>
      </div>
      <div className="col-span-2 row-span-2 flex flex-col items-center justify-center gap-1 rounded-[5px] border border-[#E3E6EC] bg-white p-1">
        <span className="grid h-5 w-5 grid-cols-3 gap-px">
          {Array.from({ length: 9 }).map((_, i) => (
            <span key={i} className={i % 2 === 0 ? 'bg-[#15171C]' : 'bg-transparent'} />
          ))}
        </span>
        <Bar className="h-1 w-6 bg-[#3B5BDB]" />
      </div>
      <div className="col-span-3 rounded-[5px] border border-[#E3E6EC] bg-white p-1">
        <Bar className="h-1 w-7 bg-[#CDD2DC]" />
      </div>
      <div className="col-span-3 rounded-[5px] border border-[#E3E6EC] bg-white p-1">
        <Bar className="h-1 w-9 bg-[#CDD2DC]" />
      </div>
    </div>
  );
}

function Glass() {
  return (
    <div className="relative h-full overflow-hidden bg-[#0C1020] p-2">
      <span className="absolute -left-4 -top-4 h-16 w-16 rounded-full bg-[#5A6EDC]/40" />
      <span className="absolute -bottom-6 -right-4 h-16 w-16 rounded-full bg-[#329696]/30" />
      <div className="relative mx-auto mb-1.5 flex h-3.5 w-4/5 items-center justify-center gap-1 rounded-full border border-white/20 bg-white/10">
        <Bar className="h-1 w-3 bg-white/60" />
        <Bar className="h-1 w-3 bg-white/30" />
        <Bar className="h-1 w-3 bg-white/30" />
      </div>
      <div className="relative mb-1 flex items-center justify-between rounded-lg border border-white/20 border-t-white/40 bg-white/10 p-1.5">
        <div className="space-y-1">
          <Bar className="h-1 w-8 bg-white/80" />
          <Bar className="h-1 w-12 bg-[#A3B1FF]/70" />
        </div>
        <span className="h-6 w-6 rounded-full border-[3px] border-[#A3B1FF]/80 border-r-white/10" />
      </div>
      <div className="relative rounded-lg border border-white/20 border-t-white/40 bg-white/10 p-1.5">
        <Bar className="h-1 w-10 bg-white/50" />
      </div>
    </div>
  );
}

function Minimal() {
  return (
    <div className="h-full bg-[#FAFAF7] px-2.5 py-2">
      <div className="mb-2 flex items-center justify-between border-b-2 border-[#111] pb-1">
        <Bar className="h-1 w-6 bg-[#111]" />
        <Bar className="h-1 w-3 bg-[#74726E]" />
      </div>
      <p className="font-sans text-[15px] font-bold leading-none tracking-tight text-[#111]">alice</p>
      <p className="mt-1 font-sans text-[9px] font-light tabular-nums text-[#111]">
        12.4 <span className="text-[#74726E]">/ 50 GB</span>
      </p>
      <div className="mt-1.5 h-[2px] w-full bg-[#E4E2DC]">
        <div className="h-full w-1/4 bg-[#0F766E]" />
      </div>
      <div className="mt-2 grid grid-cols-3 gap-2 border-t border-[#BDBAB2] pt-1">
        <Bar className="h-1 w-4 bg-[#74726E]" />
        <Bar className="h-1 w-4 bg-[#74726E]" />
        <Bar className="h-1 w-4 bg-[#74726E]" />
      </div>
    </div>
  );
}

function MobileApp() {
  return (
    <div className="flex h-full items-center justify-center bg-[#E9EBF1]">
      <div className="relative flex h-[calc(100%-8px)] w-[62%] flex-col overflow-hidden rounded-[9px] border border-[#D2D6E0] bg-[#F4F5F9]">
        <div className="flex items-center justify-between rounded-b-[8px] bg-gradient-to-br from-[#2F6BF0] to-[#5B3FD1] px-1.5 py-1.5">
          <div className="space-y-1">
            <Bar className="h-1 w-6 bg-white" />
            <Bar className="h-1 w-4 bg-white/60" />
          </div>
          <span className="h-5 w-5 rounded-full border-2 border-white/90 border-r-white/20" />
        </div>
        <div className="flex gap-1 px-1.5 pt-1.5">
          <Bar className="h-2 w-5 border border-[#D2D6E0] bg-white" />
          <Bar className="h-2 w-5 border border-[#D2D6E0] bg-white" />
          <Bar className="h-2 w-5 border border-[#D2D6E0] bg-white" />
        </div>
        <div className="flex gap-1 overflow-hidden px-1.5 pt-1.5">
          <span className="h-5 w-8 shrink-0 rounded-[4px] border border-[#E5E7EE] bg-white" />
          <span className="h-5 w-8 shrink-0 rounded-[4px] border border-[#E5E7EE] bg-white" />
        </div>
        <div className="mt-auto flex gap-1 border-t border-[#E5E7EE] bg-white p-1">
          <Bar className="h-2 flex-1 bg-[#2F6BF0]" />
          <Bar className="h-2 flex-1 bg-[#D2D6E0]" />
          <Bar className="h-2 flex-1 bg-[#D2D6E0]" />
        </div>
      </div>
    </div>
  );
}

export function SubTemplateThumb({ template, className }: Props) {
  return (
    <div
      aria-hidden="true"
      dir="ltr"
      className={cn('h-24 w-full overflow-hidden rounded-[6px] border border-hairline', className)}
    >
      {template === 'bento' && <Bento />}
      {template === 'glass' && <Glass />}
      {template === 'minimal' && <Minimal />}
      {template === 'mobile_app' && <MobileApp />}
    </div>
  );
}
