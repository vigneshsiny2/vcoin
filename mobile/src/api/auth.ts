// ═══════════════════════════════════════════════════════════════════════════
// Auth API
// ═══════════════════════════════════════════════════════════════════════════

import apiClient from './client';
import { ENDPOINTS } from '@constants/api';
import type {
    AuthTokens,
    LoginResult,
    Session,
    TwoFASetup,
    User,
} from '../types/index';

export async function login(
    email: string,
    password: string,
    deviceId: string,
): Promise<LoginResult> {
    const { data } = await apiClient.post<LoginResult>(
        ENDPOINTS.AUTH.LOGIN,
        { email, password, deviceId },
    );
    return data;
}

export async function register(
    email: string,
    password: string,
    referralCode?: string,
): Promise<{ tokens: AuthTokens; user: User }> {
    const { data } = await apiClient.post<{ tokens: AuthTokens; user: User }>(
        ENDPOINTS.AUTH.REGISTER,
        { email, password, referralCode },
    );
    return data;
}

export async function verify2FA(
    tempToken: string,
    totpCode: string,
): Promise<{ tokens: AuthTokens; user: User }> {
    const { data } = await apiClient.post<{ tokens: AuthTokens; user: User }>(
        ENDPOINTS.AUTH.LOGIN_2FA,
        { totpCode },
        { headers: { Authorization: `Bearer ${tempToken}` } },
    );
    return data;
}

export async function refreshTokens(
    refreshToken: string,
): Promise<AuthTokens> {
    const { data } = await apiClient.post<AuthTokens>(
        ENDPOINTS.AUTH.REFRESH,
        { refreshToken },
    );
    return data;
}

export async function logout(): Promise<void> {
    await apiClient.post(ENDPOINTS.AUTH.LOGOUT);
}

export async function logoutAll(): Promise<void> {
    await apiClient.post(ENDPOINTS.AUTH.LOGOUT_ALL);
}

export async function getActiveSessions(): Promise<Session[]> {
    const { data } = await apiClient.get<Session[]>(ENDPOINTS.AUTH.SESSIONS);
    return data;
}

export async function revokeSession(sessionId: string): Promise<void> {
    await apiClient.delete(`${ENDPOINTS.AUTH.SESSIONS}/${sessionId}`);
}

export async function setup2FA(): Promise<TwoFASetup> {
    const { data } = await apiClient.post<TwoFASetup>(ENDPOINTS.AUTH.SETUP_2FA);
    return data;
}

export async function enable2FA(totpCode: string): Promise<void> {
    await apiClient.post(ENDPOINTS.AUTH.ENABLE_2FA, { totpCode });
}

export async function disable2FA(
    totpCode: string,
    password: string,
): Promise<void> {
    await apiClient.post(ENDPOINTS.AUTH.DISABLE_2FA, { totpCode, password });
}

export async function changePassword(
    oldPassword: string,
    newPassword: string,
): Promise<void> {
    await apiClient.post(ENDPOINTS.AUTH.CHANGE_PASSWORD, {
        oldPassword,
        newPassword,
    });
}
