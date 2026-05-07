// ═══════════════════════════════════════════════════════════════════════════
// Theme — Provider + Hook
// ═══════════════════════════════════════════════════════════════════════════

import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { ColorScheme, darkColors, lightColors } from './colors';
import { typography } from './typography';
import { spacing } from './spacing';
import { ASYNC_STORAGE_KEYS } from '@constants/storage';

// ── Theme interface ─────────────────────────────────────────────────────

export interface Theme {
    colors: ColorScheme;
    typography: typeof typography;
    spacing: typeof spacing;
    isDark: boolean;
}

interface ThemeContextValue extends Theme {
    toggleTheme: () => void;
}

const ThemeContext = createContext<ThemeContextValue | null>(null);

// ── Provider ────────────────────────────────────────────────────────────

interface ThemeProviderProps {
    children: React.ReactNode;
}

export function ThemeProvider({ children }: ThemeProviderProps): React.JSX.Element {
    const [isDark, setIsDark] = useState(true); // dark by default for crypto

    useEffect(() => {
        const loadTheme = async (): Promise<void> => {
            try {
                const saved = await AsyncStorage.getItem(ASYNC_STORAGE_KEYS.THEME);
                if (saved === 'light') setIsDark(false);
                if (saved === 'dark') setIsDark(true);
            } catch {
                // Keep default (dark)
            }
        };
        loadTheme();
    }, []);

    const toggleTheme = useCallback((): void => {
        setIsDark((prev) => {
            const next = !prev;
            AsyncStorage.setItem(ASYNC_STORAGE_KEYS.THEME, next ? 'dark' : 'light').catch(() => { });
            return next;
        });
    }, []);

    const value = useMemo<ThemeContextValue>(
        () => ({
            colors: isDark ? darkColors : lightColors,
            typography,
            spacing,
            isDark,
            toggleTheme,
        }),
        [isDark, toggleTheme],
    );

    return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

// ── Hook ────────────────────────────────────────────────────────────────

export function useTheme(): ThemeContextValue {
    const ctx = useContext(ThemeContext);
    if (!ctx) {
        throw new Error('useTheme must be used within a ThemeProvider');
    }
    return ctx;
}

// Re-exports
export { darkColors, lightColors, typography, spacing };
export type { ColorScheme };
