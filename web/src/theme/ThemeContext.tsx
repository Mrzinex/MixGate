import React, { createContext, useContext, useEffect, useMemo, useState } from 'react';

export type ThemeMode = 'dark' | 'light';
export type ThemeId = 'indigo' | 'obsidian' | 'cream' | 'arctic' | 'daylight';
export type AccentTheme = 'theme' | 'emerald' | 'blue' | 'violet' | 'amber' | 'mono';

export interface ThemePreset {
  id: ThemeId;
  labelEn: string;
  labelFa: string;
  dark: boolean;
  canvas: string;
  accent: string;
}

export const THEME_PRESETS: ThemePreset[] = [
  { id: 'indigo', labelEn: 'Midnight Slate', labelFa: 'سرمه‌ای آرام', dark: true, canvas: '#0D1117', accent: '#5A8DEE' },
  { id: 'obsidian', labelEn: 'Matte Graphite', labelFa: 'گرافیت مات', dark: true, canvas: '#0C0C0E', accent: '#DADAE0' },
  { id: 'cream', labelEn: 'Cream & Ink', labelFa: 'کرمی و ذغالی', dark: false, canvas: '#FAF8F4', accent: '#202227' },
  { id: 'arctic', labelEn: 'Arctic Mist', labelFa: 'آبی ملایم', dark: false, canvas: '#F5F8FC', accent: '#2563D8' },
  { id: 'daylight', labelEn: 'Soft Daylight', labelFa: 'روشن ملایم', dark: false, canvas: '#F7F8FA', accent: '#0D8A66' },
];

export interface AccentPreset {
  id: Exclude<AccentTheme, 'theme'>;
  labelEn: string;
  labelFa: string;
  darkSwatch: string;
  lightSwatch: string;
}

export const ACCENT_PRESETS: AccentPreset[] = [
  { id: 'emerald', labelEn: 'Emerald', labelFa: 'زمردی', darkSwatch: '#10B981', lightSwatch: '#059669' },
  { id: 'blue', labelEn: 'Blue', labelFa: 'آبی', darkSwatch: '#3B82F6', lightSwatch: '#2563EB' },
  { id: 'violet', labelEn: 'Violet', labelFa: 'بنفش', darkSwatch: '#8B5CF6', lightSwatch: '#7C3AED' },
  { id: 'amber', labelEn: 'Amber', labelFa: 'کهربایی', darkSwatch: '#F59E0B', lightSwatch: '#D97706' },
  { id: 'mono', labelEn: 'Monochrome', labelFa: 'تک‌رنگ', darkSwatch: '#E4E4E7', lightSwatch: '#18181B' },
];

const THEME_STORAGE_KEY = 'mixgate_theme_id';
const ACCENT_STORAGE_KEY = 'mixgate_accent_v2';

interface ThemeContextValue {
  theme: ThemeMode;
  themeId: ThemeId;
  setThemeId: (id: ThemeId) => void;
  setTheme: (theme: ThemeMode) => void;
  toggleTheme: () => void;
  accent: AccentTheme;
  setAccent: (accent: AccentTheme) => void;
}

const ThemeContext = createContext<ThemeContextValue | null>(null);

function isThemeId(value: string | null): value is ThemeId {
  return THEME_PRESETS.some((p) => p.id === value);
}

function loadInitialThemeId(): ThemeId {
  try {
    const saved = window.localStorage.getItem(THEME_STORAGE_KEY);
    if (isThemeId(saved)) {
      return saved;
    }
  } catch {
  }
  return 'indigo';
}

function loadInitialAccent(): AccentTheme {
  try {
    const saved = window.localStorage.getItem(ACCENT_STORAGE_KEY);
    if (saved === 'emerald' || saved === 'blue' || saved === 'violet' || saved === 'amber' || saved === 'mono') {
      return saved;
    }
  } catch {
  }
  return 'theme';
}

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [themeId, setThemeIdState] = useState<ThemeId>(loadInitialThemeId);
  const [accent, setAccentState] = useState<AccentTheme>(loadInitialAccent);

  const isDark = THEME_PRESETS.find((p) => p.id === themeId)?.dark ?? true;
  const theme: ThemeMode = isDark ? 'dark' : 'light';

  useEffect(() => {
    const root = document.documentElement;
    root.dataset.theme = themeId;
    root.classList.toggle('dark', isDark);
    root.style.colorScheme = isDark ? 'dark' : 'light';
    try {
      window.localStorage.setItem(THEME_STORAGE_KEY, themeId);
    } catch {
    }
  }, [themeId, isDark]);

  useEffect(() => {
    const root = document.documentElement;
    root.dataset.accent = accent;
    try {
      window.localStorage.setItem(ACCENT_STORAGE_KEY, accent);
    } catch {
    }
  }, [accent]);

  const value = useMemo<ThemeContextValue>(
    () => ({
      theme,
      themeId,
      setThemeId: (id: ThemeId) => setThemeIdState(id),
      setTheme: (next: ThemeMode) => setThemeIdState(next === 'dark' ? 'indigo' : 'daylight'),
      toggleTheme: () => setThemeIdState((prev) => (THEME_PRESETS.find((p) => p.id === prev)?.dark ? 'daylight' : 'indigo')),
      accent,
      setAccent: (next: AccentTheme) => setAccentState(next),
    }),
    [theme, themeId, accent],
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): ThemeContextValue {
  const ctx = useContext(ThemeContext);
  if (!ctx) {
    throw new Error('useTheme must be used within ThemeProvider');
  }
  return ctx;
}
