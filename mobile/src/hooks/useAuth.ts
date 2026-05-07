// ═══════════════════════════════════════════════════════════════════════════
// useAuth Hook
// ═══════════════════════════════════════════════════════════════════════════

import { useCallback } from 'react';
import { useAppDispatch, useAppSelector } from '@store/index';
import {
    loginThunk,
    login2FAThunk,
    logoutThunk,
    clearError,
} from '@store/slices/authSlice';
import { storageService } from '@services/StorageService';

export function useAuth() {
    const dispatch = useAppDispatch();
    const {
        user,
        isAuthenticated,
        isLoading,
        error,
        requiresTwoFA,
        tempToken,
        isBiometricEnabled,
    } = useAppSelector((s) => s.auth);

    const login = useCallback(
        async (email: string, password: string): Promise<void> => {
            const deviceId = await storageService.getOrCreateDeviceId();
            dispatch(loginThunk({ email, password, deviceId }));
        },
        [dispatch],
    );

    const login2FA = useCallback(
        (token: string, code: string): void => {
            dispatch(login2FAThunk({ tempToken: token, totpCode: code }));
        },
        [dispatch],
    );

    const logout = useCallback((): void => {
        dispatch(logoutThunk());
    }, [dispatch]);

    const dismissError = useCallback((): void => {
        dispatch(clearError());
    }, [dispatch]);

    return {
        user,
        isAuthenticated,
        isLoading,
        error,
        requiresTwoFA,
        tempToken,
        isBiometricEnabled,
        login,
        login2FA,
        logout,
        dismissError,
    };
}
