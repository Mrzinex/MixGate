import React, { useEffect, useMemo, useRef, useState } from 'react';
import { NavLink, useLocation, useNavigate } from 'react-router-dom';
import {
  ArrowElbowDownLeft,
  ArrowsLeftRight,
  BookOpen,
  DownloadSimple,
  Eye,
  EyeSlash,
  GearSix,
  GitBranch,
  GithubLogo,
  Globe,
  Graph,
  HardDrives,
  List,
  MagnifyingGlass,
  Pulse,
  Robot,
  SignOut,
  UploadSimple,
  UserGear,
  Users,
  X,
  type Icon,
} from '@phosphor-icons/react';
import type { Admin } from '../types';
import { useI18n } from '../i18n/I18nContext';
import { usePrivacy } from '../theme/PrivacyContext';
import { canAccessSection, type SectionKey } from '../lib/permissions';
import { cn } from '../lib/utils';
import { BrandLogo } from './BrandLogo';
import { ThemeSwitcher } from './ui/Primitives';

interface LayoutProps {
  admin: Admin;
  onLogout: () => void;
  children: React.ReactNode;
}

interface NavItemDef {
  key: SectionKey;
  to: string;
  icon: Icon;
  end: boolean;
}

interface NavGroupDef {
  groupKey: 'overview' | 'management' | 'network' | 'administration' | 'system';
  items: NavItemDef[];
}

const navGroups: NavGroupDef[] = [
  {
    groupKey: 'overview',
    items: [{ key: 'info', to: '/', icon: Pulse, end: true }],
  },
  {
    groupKey: 'management',
    items: [
      { key: 'client', to: '/clients', icon: Users, end: false },
      { key: 'inbound', to: '/inbounds', icon: DownloadSimple, end: false },
      { key: 'hosts', to: '/hosts', icon: Globe, end: false },
    ],
  },
  {
    groupKey: 'network',
    items: [
      { key: 'tunnels', to: '/tunnels', icon: Graph, end: false },
      { key: 'nodes', to: '/nodes', icon: HardDrives, end: false },
      { key: 'outbound', to: '/outbounds', icon: UploadSimple, end: false },
      { key: 'routing', to: '/routing', icon: GitBranch, end: false },
    ],
  },
  {
    groupKey: 'administration',
    items: [
      { key: 'admins', to: '/admins', icon: UserGear, end: false },
      { key: 'migration', to: '/migration', icon: ArrowsLeftRight, end: false },
    ],
  },
  {
    groupKey: 'system',
    items: [
      { key: 'settings', to: '/settings', icon: GearSix, end: false },
      { key: 'bot', to: '/bot', icon: Robot, end: false },
      { key: 'docs', to: '/api-docs', icon: BookOpen, end: false },
    ],
  },
];

function NavSearch({
  items,
  onClose,
}: {
  items: { to: string; label: string; icon: Icon }[];
  onClose: () => void;
}) {
  const { t, lang } = useI18n();
  const isRTL = lang === 'fa';
  const navigate = useNavigate();
  const [query, setQuery] = useState('');
  const [cursor, setCursor] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  const results = useMemo(() => {
    const q = query.trim().toLowerCase();
    return q ? items.filter((i) => i.label.toLowerCase().includes(q)) : items;
  }, [items, query]);

  const go = (to: string) => {
    navigate(to);
    onClose();
  };

  return (
    <div
      className="backdrop-fade fixed inset-0 z-[80] flex items-start justify-center bg-[var(--overlay)] p-3 pt-[12vh]"
      onClick={onClose}
    >
      <div
        className="glass-modal w-full max-w-md overflow-hidden rounded-[24px]"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-2 border-b border-[var(--border-glass)] px-4">
          <MagnifyingGlass size={16} className="shrink-0 text-inkMuted" />
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
              setCursor(0);
            }}
            onKeyDown={(e) => {
              if (e.key === 'Escape') onClose();
              if (e.key === 'ArrowDown') {
                e.preventDefault();
                setCursor((c) => Math.min(c + 1, results.length - 1));
              }
              if (e.key === 'ArrowUp') {
                e.preventDefault();
                setCursor((c) => Math.max(c - 1, 0));
              }
              if (e.key === 'Enter' && results[cursor]) go(results[cursor].to);
            }}
            placeholder={t.search}
            className="h-12 w-full bg-transparent text-[13px] text-ink placeholder:text-inkMuted focus:outline-none"
          />
        </div>
        <div className="max-h-72 overflow-y-auto p-1.5">
          {results.map((item, idx) => {
            const ItemIcon = item.icon;
            return (
              <button
                key={item.to}
                type="button"
                onMouseEnter={() => setCursor(idx)}
                onClick={() => go(item.to)}
                className={cn(
                  'flex h-10 w-full items-center gap-2.5 rounded-[12px] px-2 text-start text-[13px] text-inkSecondary',
                  idx === cursor && 'bg-subtle text-ink',
                )}
              >
                <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-[9px] bg-inset">
                  <ItemIcon size={16} weight={idx === cursor ? 'fill' : 'duotone'} />
                </span>
                <span className="flex-1 truncate">{item.label}</span>
                {idx === cursor && <ArrowElbowDownLeft size={14} mirrored={isRTL} className="text-inkMuted" />}
              </button>
            );
          })}
        </div>
      </div>
    </div>
  );
}

export function Layout({ admin, onLogout, children }: LayoutProps) {
  const [mobileOpen, setMobileOpen] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const { lang, toggleLang, t } = useI18n();
  const { privacyMode, togglePrivacyMode } = usePrivacy();
  const location = useLocation();
  const isRTL = lang === 'fa';

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setSearchOpen(true);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  useEffect(() => {
    setMobileOpen(false);
  }, [location.pathname]);

  const visibleGroups = navGroups
    .map((group) => ({
      ...group,
      items: group.items.filter((item) => canAccessSection(admin, item.key)),
    }))
    .filter((group) => group.items.length > 0);

  const flatItems = visibleGroups.flatMap((g) => g.items);

  const activeNavItem = flatItems.find((item) =>
    item.end ? location.pathname === item.to : location.pathname.startsWith(item.to),
  );

  const searchItems = flatItems.map((item) => ({
    to: item.to,
    label: t.nav[item.key],
    icon: item.icon,
  }));

  const sidebarContent = (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex h-14 shrink-0 items-center justify-between border-b border-[var(--border-glass)] px-4">
        <div className="flex items-center gap-2.5">
          <div className="mg-sharp flex h-8 w-8 items-center justify-center rounded-[9px]">
            <BrandLogo className="h-5 w-5" />
          </div>
          <span className="text-[15px] font-semibold tracking-tight text-ink">{t.appName}</span>
        </div>
        <button
          type="button"
          onClick={() => setMobileOpen(false)}
          className="flex h-7 w-7 items-center justify-center rounded-[9px] text-inkMuted hover:bg-subtle hover:text-ink lg:hidden"
        >
          <X size={16} />
        </button>
      </div>

      <nav className="flex-1 space-y-4 overflow-y-auto px-2.5 py-3">
        {visibleGroups.map((group) => (
          <div key={group.groupKey}>
            <div className="mb-1 px-2.5 text-[11px] font-medium uppercase tracking-wider text-inkMuted">
              {t.navGroups[group.groupKey]}
            </div>
            <div className="space-y-0.5">
              {group.items.map((item) => {
                const ItemIcon = item.icon;
                return (
                  <NavLink
                    key={item.to}
                    to={item.to}
                    end={item.end}
                    onClick={() => setMobileOpen(false)}
                    className={({ isActive }) =>
                      cn(
                        'flex h-10 items-center gap-2.5 rounded-[12px] px-1.5 text-[13px] font-medium transition-colors duration-150',
                        isActive
                          ? 'bg-subtle text-ink'
                          : 'text-inkSecondary hover:bg-subtle/60 hover:text-ink',
                      )
                    }
                  >
                    {({ isActive }) => (
                      <>
                        <span
                          className={cn(
                            'flex h-7 w-7 shrink-0 items-center justify-center rounded-[9px] transition-colors',
                            isActive ? 'bg-accent text-accentFg' : 'bg-inset text-inkMuted',
                          )}
                        >
                          <ItemIcon size={16} weight={isActive ? 'fill' : 'duotone'} />
                        </span>
                        <span className="truncate">{t.nav[item.key]}</span>
                      </>
                    )}
                  </NavLink>
                );
              })}
            </div>
          </div>
        ))}
      </nav>

      <div className="shrink-0 border-t border-[var(--border-glass)] p-3">
        <div className="flex items-center gap-2">
          <div className="min-w-0 flex-1">
            <div className="truncate text-xs font-medium text-ink">{admin.username}</div>
            <div className="text-[11px] text-inkMuted">
              {admin.role === 'super_admin' ? t.superShort : t.reseller}
            </div>
          </div>
          <a
            href="https://github.com/Mrzinex/MixGate"
            target="_blank"
            rel="noopener noreferrer"
            aria-label="GitHub"
            className="flex h-8 w-8 items-center justify-center rounded-[9px] text-inkMuted transition-colors hover:bg-subtle hover:text-ink"
          >
            <GithubLogo size={16} />
          </a>
          <button
            type="button"
            onClick={onLogout}
            aria-label={t.signOut}
            title={t.signOut}
            className="flex h-8 w-8 items-center justify-center rounded-[9px] text-inkMuted transition-colors hover:bg-bad/10 hover:text-bad"
          >
            <SignOut size={16} mirrored={isRTL} />
          </button>
        </div>
      </div>
    </div>
  );

  const utilityBtn =
    'mg-sharp inline-flex h-8 items-center justify-center gap-1.5 rounded-[4px] px-2.5 text-xs font-medium text-inkSecondary transition-colors hover:border-hairlineHover hover:bg-subtle hover:text-ink';

  return (
    <div className="flex min-h-dvh w-full max-w-full text-ink lg:h-dvh lg:overflow-hidden">
      <aside className="glass-sidebar hidden border-e border-[var(--border-glass)] lg:flex lg:h-dvh lg:w-[248px] lg:shrink-0 lg:flex-col lg:overflow-hidden">
        {sidebarContent}
      </aside>

      {mobileOpen && (
        <div className="fixed inset-0 z-40 flex lg:hidden">
          <div className="backdrop-fade fixed inset-0 bg-[var(--overlay)]" onClick={() => setMobileOpen(false)} />
          <aside className="sheet-slide mg-glass relative z-50 m-2 h-[calc(100%-16px)] w-[min(260px,calc(100vw-48px))] overflow-hidden rounded-[24px]">
            {sidebarContent}
          </aside>
        </div>
      )}

      <div className="flex min-w-0 flex-1 flex-col lg:h-dvh lg:overflow-hidden">
        <header className="glass-panel sticky top-0 z-30 flex h-14 shrink-0 items-center justify-between gap-2 px-3 sm:px-6">
          <div className="flex min-w-0 items-center gap-2">
            <button
              type="button"
              onClick={() => setMobileOpen(true)}
              aria-label={t.openMenu}
              className="flex h-8 w-8 shrink-0 items-center justify-center rounded-[9px] text-inkSecondary hover:bg-subtle hover:text-ink lg:hidden"
            >
              <List size={18} />
            </button>
            <h1 className="truncate text-[16px] font-semibold tracking-tight text-ink">
              {activeNavItem ? t.nav[activeNavItem.key] : t.appName}
            </h1>
          </div>

          <div className="flex shrink-0 items-center gap-1.5">
            <button
              type="button"
              onClick={() => setSearchOpen(true)}
              aria-label={t.search}
              className={cn(utilityBtn, 'sm:w-44 sm:justify-start sm:text-inkMuted')}
            >
              <MagnifyingGlass size={14} />
              <span className="hidden flex-1 text-start sm:inline">{t.search}</span>
              <kbd className="hidden rounded-[2px] border border-[var(--border-sharp)] px-1 font-mono text-[10px] sm:inline">⌘K</kbd>
            </button>
            <button
              type="button"
              onClick={togglePrivacyMode}
              title={privacyMode ? t.privacyDisableHint : t.privacyEnableHint}
              aria-label={t.privacyMode}
              aria-pressed={privacyMode}
              className={cn(
                utilityBtn,
                'w-8 px-0',
                privacyMode && 'border-accent bg-accent/15 text-accent hover:border-accent hover:text-accent',
              )}
            >
              {privacyMode ? <EyeSlash size={14} /> : <Eye size={14} />}
            </button>
            <ThemeSwitcher />
            <button type="button" onClick={toggleLang} className={cn(utilityBtn, 'min-w-[44px]')}>
              {lang === 'en' ? 'فا' : 'EN'}
            </button>
          </div>
        </header>

        <main className="min-w-0 flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-[1440px] p-3 sm:p-6">{children}</div>
        </main>
      </div>

      {searchOpen && <NavSearch items={searchItems} onClose={() => setSearchOpen(false)} />}
    </div>
  );
}
