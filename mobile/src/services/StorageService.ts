// ═══════════════════════════════════════════════════════════════════════════
// Secure Storage Service
// ═══════════════════════════════════════════════════════════════════════════

import * as SecureStore from 'expo-secure-store';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { v4 as uuidv4 } from 'uuid';
import { STORAGE_KEYS, ASYNC_STORAGE_KEYS } from '@constants/storage';
import type { User } from '@types/auth';

class StorageService {
    // ── Tokens (SecureStore — encrypted) ────────────────────────────────

    async setAccessToken(token: string): Promise<void> {
        try {
            await SecureStore.setItemAsync(STORAGE_KEYS.ACCESS_TOKEN, token);
        } catch {
            if (__DEV__) console.warn('StorageService: failed to store access token');
        }
    }

    async getAccessToken(): Promise<string | null> {
        try {
            return await SecureStore.getItemAsync(STORAGE_KEYS.ACCESS_TOKEN);
        } catch {
            return null;
        }
    }

    async removeAccessToken(): Promise<void> {
        try {
            await SecureStore.deleteItemAsync(STORAGE_KEYS.ACCESS_TOKEN);
        } catch {
            // ignore
        }
    }

    async setRefreshToken(token: string): Promise<void> {
        try {
            await SecureStore.setItemAsync(STORAGE_KEYS.REFRESH_TOKEN, token);
        } catch {
            if (__DEV__) console.warn('StorageService: failed to store refresh token');
        }
    }

    async getRefreshToken(): Promise<string | null> {
        try {
            return await SecureStore.getItemAsync(STORAGE_KEYS.REFRESH_TOKEN);
        } catch {
            return null;
        }
    }

    async removeRefreshToken(): Promise<void> {
        try {
            await SecureStore.deleteItemAsync(STORAGE_KEYS.REFRESH_TOKEN);
        } catch {
            // ignore
        }
    }

    // ── User (SecureStore) ──────────────────────────────────────────────

    async setUser(user: User): Promise<void> {
        try {
            await SecureStore.setItemAsync(STORAGE_KEYS.USER, JSON.stringify(user));
        } catch {
            if (__DEV__) console.warn('StorageService: failed to store user');
        }
    }

    async getUser(): Promise<User | null> {
        try {
            const raw = await SecureStore.getItemAsync(STORAGE_KEYS.USER);
            if (!raw) return null;
            return JSON.parse(raw) as User;
        } catch {
            return null;
        }
    }

    async removeUser(): Promise<void> {
        try {
            await SecureStore.deleteItemAsync(STORAGE_KEYS.USER);
        } catch {
            // ignore
        }
    }

    // ── Device ID (SecureStore — persistent across reinstalls on iOS) ──

    async getOrCreateDeviceId(): Promise<string> {
        try {
            const existing = await SecureStore.getItemAsync(STORAGE_KEYS.DEVICE_ID);
            if (existing) return existing;
            const id = uuidv4();
            await SecureStore.setItemAsync(STORAGE_KEYS.DEVICE_ID, id);
            return id;
        } catch {
            return uuidv4(); // fallback ephemeral ID
        }
    }

    // ── Biometric (SecureStore) ─────────────────────────────────────────

    async setBiometricToken(token: string): Promise<void> {
        try {
            await SecureStore.setItemAsync(STORAGE_KEYS.BIOMETRIC_TOKEN, token);
        } catch {
            if (__DEV__) console.warn('StorageService: failed to store biometric token');
        }
    }

    async getBiometricToken(): Promise<string | null> {
        try {
            return await SecureStore.getItemAsync(STORAGE_KEYS.BIOMETRIC_TOKEN);
        } catch {
            return null;
        }
    }

    async clearBiometricToken(): Promise<void> {
        try {
            await SecureStore.deleteItemAsync(STORAGE_KEYS.BIOMETRIC_TOKEN);
        } catch {
            // ignore
        }
    }

    async setBiometricEnabled(enabled: boolean): Promise<void> {
        try {
            await SecureStore.setItemAsync(
                STORAGE_KEYS.BIOMETRIC_ENABLED,
                enabled ? 'true' : 'false',
            );
        } catch {
            // ignore
        }
    }

    async isBiometricEnabled(): Promise<boolean> {
        try {
            const val = await SecureStore.getItemAsync(STORAGE_KEYS.BIOMETRIC_ENABLED);
            return val === 'true';
        } catch {
            return false;
        }
    }

    // ── Preferences (AsyncStorage — non-sensitive) ──────────────────────

    async setTheme(theme: 'dark' | 'light'): Promise<void> {
        try {
            await AsyncStorage.setItem(ASYNC_STORAGE_KEYS.THEME, theme);
        } catch {
            // ignore
        }
    }

    async getTheme(): Promise<'dark' | 'light' | null> {
        try {
            const val = await AsyncStorage.getItem(ASYNC_STORAGE_KEYS.THEME);
            if (val === 'dark' || val === 'light') return val;
            return null;
        } catch {
            return null;
        }
    }

    async setBalanceHidden(hidden: boolean): Promise<void> {
        try {
            await AsyncStorage.setItem(ASYNC_STORAGE_KEYS.BALANCE_HIDDEN, hidden ? 'true' : 'false');
        } catch {
            // ignore
        }
    }

    async isBalanceHidden(): Promise<boolean> {
        try {
            const val = await AsyncStorage.getItem(ASYNC_STORAGE_KEYS.BALANCE_HIDDEN);
            return val === 'true';
        } catch {
            return false;
        }
    }

    async setFavoriteSymbols(symbols: string[]): Promise<void> {
        try {
            await AsyncStorage.setItem(ASYNC_STORAGE_KEYS.FAVORITE_SYMBOLS, JSON.stringify(symbols));
        } catch {
            // ignore
        }
    }

    async getFavoriteSymbols(): Promise<string[]> {
        try {
            const raw = await AsyncStorage.getItem(ASYNC_STORAGE_KEYS.FAVORITE_SYMBOLS);
            if (!raw) return [];
            return JSON.parse(raw) as string[];
        } catch {
            return [];
        }
    }

    // ── Clear all auth data on logout ───────────────────────────────────

    async clearAuthData(): Promise<void> {
        await Promise.all([
            this.removeAccessToken(),
            this.removeRefreshToken(),
            this.removeUser(),
            this.clearBiometricToken(),
        ]);
        // Keep: theme, favorites, device ID, biometric enabled flag
    }
}

export const storageService = new StorageService();
