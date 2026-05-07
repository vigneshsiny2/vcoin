// ═══════════════════════════════════════════════════════════════════════════
// Auth Slice
// ═══════════════════════════════════════════════════════════════════════════

import { createSlice, createAsyncThunk, PayloadAction } from '@reduxjs/toolkit';
import type { AuthTokens, User } from '../../types/auth';
import * as authAPI from '@api/auth';
import { storageService } from '@services/StorageService';

interface AuthState {
    user: User | null;
    tokens: AuthTokens | null;
    isAuthenticated: boolean;
    isLoading: boolean;
    isBootstrapping: boolean;
    isBiometricEnabled: boolean;
    error: string | null;
    requiresTwoFA: boolean;
    tempToken: string | null;
}

const initialState: AuthState = {
    user: null,
    tokens: null,
    isAuthenticated: false,
    isLoading: false,
    isBootstrapping: true, // starts true for splash
    isBiometricEnabled: false,
    error: null,
    requiresTwoFA: false,
    tempToken: null,
};

// ── Async Thunks ────────────────────────────────────────────────────────

export const loginThunk = createAsyncThunk(
    'auth/login',
    async (
        { email, password, deviceId }: { email: string; password: string; deviceId: string },
        { rejectWithValue },
    ) => {
        try {
            const result = await authAPI.login(email, password, deviceId);
            if (result.requiresTwoFA) {
                return { requiresTwoFA: true as const, tempToken: result.tempToken };
            }
            await storageService.setAccessToken(result.tokens.accessToken);
            await storageService.setRefreshToken(result.tokens.refreshToken);
            await storageService.setUser(result.user);
            return { requiresTwoFA: false as const, tokens: result.tokens, user: result.user };
        } catch (error: unknown) {
            // Extract Axios response body error first, then fall back to error.message
            let message = 'Login failed';
            if (error && typeof error === 'object') {
                const axiosErr = error as { response?: { data?: { error?: string; message?: string } }; message?: string };
                message =
                    axiosErr.response?.data?.error ||
                    axiosErr.response?.data?.message ||
                    axiosErr.message ||
                    'Login failed';
            }
            return rejectWithValue(message);
        }
    },
);

export const login2FAThunk = createAsyncThunk(
    'auth/login2FA',
    async (
        { tempToken, totpCode }: { tempToken: string; totpCode: string },
        { rejectWithValue },
    ) => {
        try {
            const { tokens, user } = await authAPI.verify2FA(tempToken, totpCode);
            await storageService.setAccessToken(tokens.accessToken);
            await storageService.setRefreshToken(tokens.refreshToken);
            await storageService.setUser(user);
            return { tokens, user };
        } catch (error: unknown) {
            const message =
                error instanceof Error ? error.message : 'Invalid 2FA code';
            return rejectWithValue(message);
        }
    },
);

export const logoutThunk = createAsyncThunk('auth/logoutThunk', async () => {
    try {
        await authAPI.logout();
    } catch {
        // Ignore — we still clear local state
    }
    await storageService.clearAuthData();
});

export const loadStoredAuthThunk = createAsyncThunk(
    'auth/loadStored',
    async (_, { rejectWithValue }) => {
        try {
            const accessToken = await storageService.getAccessToken();
            const refreshToken = await storageService.getRefreshToken();
            const user = await storageService.getUser();
            const biometricEnabled = await storageService.isBiometricEnabled();

            if (!accessToken || !refreshToken || !user) {
                return rejectWithValue('No stored auth');
            }

            // Try a token refresh to ensure tokens are still valid
            try {
                const newTokens = await authAPI.refreshTokens(refreshToken);
                await storageService.setAccessToken(newTokens.accessToken);
                await storageService.setRefreshToken(newTokens.refreshToken);
                return { tokens: newTokens, user, biometricEnabled };
            } catch {
                // Refresh failed — tokens expired or revoked
                await storageService.clearAuthData();
                return rejectWithValue('Session expired');
            }
        } catch {
            return rejectWithValue('Storage error');
        }
    },
);

export const refreshTokensThunk = createAsyncThunk(
    'auth/refresh',
    async (_, { rejectWithValue }) => {
        try {
            const refreshToken = await storageService.getRefreshToken();
            if (!refreshToken) return rejectWithValue('No refresh token');
            const tokens = await authAPI.refreshTokens(refreshToken);
            await storageService.setAccessToken(tokens.accessToken);
            await storageService.setRefreshToken(tokens.refreshToken);
            return tokens;
        } catch (error: unknown) {
            const message =
                error instanceof Error ? error.message : 'Token refresh failed';
            return rejectWithValue(message);
        }
    },
);

// ── Slice ───────────────────────────────────────────────────────────────

const authSlice = createSlice({
    name: 'auth',
    initialState,
    reducers: {
        loginSuccess(state, action: PayloadAction<{ user: User; tokens: AuthTokens }>) {
            state.user = action.payload.user;
            state.tokens = action.payload.tokens;
            state.isAuthenticated = true;
            state.isLoading = false;
            state.isBootstrapping = false;
            state.error = null;
            state.requiresTwoFA = false;
            state.tempToken = null;
        },
        logout(state) {
            state.user = null;
            state.tokens = null;
            state.isAuthenticated = false;
            state.isLoading = false;
            state.isBootstrapping = false;
            state.error = null;
            state.requiresTwoFA = false;
            state.tempToken = null;
        },
        restoreAuth(state, action: PayloadAction<{ user: User; tokens: AuthTokens }>) {
            state.user = action.payload.user;
            state.tokens = action.payload.tokens;
            state.isAuthenticated = true;
            state.isLoading = false;
            state.isBootstrapping = false;
        },
        updateTokens(state, action: PayloadAction<AuthTokens>) {
            state.tokens = action.payload;
        },
        setRequiresTwoFA(state, action: PayloadAction<boolean>) {
            state.requiresTwoFA = action.payload;
        },
        setTempToken(state, action: PayloadAction<string | null>) {
            state.tempToken = action.payload;
        },
        setError(state, action: PayloadAction<string>) {
            state.error = action.payload;
        },
        setBiometricEnabled(state, action: PayloadAction<boolean>) {
            state.isBiometricEnabled = action.payload;
        },
        finishBootstrap(state) {
            state.isBootstrapping = false;
            state.isLoading = false;
        },
        clearError(state) {
            state.error = null;
        },
    },
    extraReducers: (builder) => {
        // ── loginThunk ──────────────────────────────────────────────────
        builder.addCase(loginThunk.pending, (state) => {
            state.isLoading = true;
            state.error = null;
        });
        builder.addCase(loginThunk.fulfilled, (state, action) => {
            if (action.payload.requiresTwoFA) {
                state.requiresTwoFA = true;
                state.tempToken = action.payload.tempToken;
                state.isLoading = false;
            } else {
                state.user = action.payload.user;
                state.tokens = action.payload.tokens;
                state.isAuthenticated = true;
                state.isLoading = false;
            }
        });
        builder.addCase(loginThunk.rejected, (state, action) => {
            state.isLoading = false;
            state.error = (action.payload as string) ?? 'Login failed';
        });

        // ── login2FAThunk ───────────────────────────────────────────────
        builder.addCase(login2FAThunk.pending, (state) => {
            state.isLoading = true;
            state.error = null;
        });
        builder.addCase(login2FAThunk.fulfilled, (state, action) => {
            state.user = action.payload.user;
            state.tokens = action.payload.tokens;
            state.isAuthenticated = true;
            state.isLoading = false;
            state.requiresTwoFA = false;
            state.tempToken = null;
        });
        builder.addCase(login2FAThunk.rejected, (state, action) => {
            state.isLoading = false;
            state.error = (action.payload as string) ?? 'Invalid code';
        });

        // ── logoutThunk ─────────────────────────────────────────────────
        builder.addCase(logoutThunk.fulfilled, (state) => {
            state.user = null;
            state.tokens = null;
            state.isAuthenticated = false;
            state.isLoading = false;
            state.isBootstrapping = false;
            state.requiresTwoFA = false;
            state.tempToken = null;
        });

        // ── loadStoredAuthThunk ─────────────────────────────────────────
        builder.addCase(loadStoredAuthThunk.pending, (state) => {
            state.isBootstrapping = true;
        });
        builder.addCase(loadStoredAuthThunk.fulfilled, (state, action) => {
            state.user = action.payload.user;
            state.tokens = action.payload.tokens;
            state.isAuthenticated = true;
            state.isLoading = false;
            state.isBootstrapping = false;
            state.isBiometricEnabled = action.payload.biometricEnabled;
        });
        builder.addCase(loadStoredAuthThunk.rejected, (state) => {
            state.isLoading = false;
            state.isAuthenticated = false;
            state.isBootstrapping = false;
        });

        // ── refreshTokensThunk ──────────────────────────────────────────
        builder.addCase(refreshTokensThunk.fulfilled, (state, action) => {
            state.tokens = action.payload;
        });
    },
});

export const {
    loginSuccess,
    logout,
    restoreAuth,
    updateTokens,
    setRequiresTwoFA,
    setTempToken,
    setError,
    setBiometricEnabled,
    finishBootstrap,
    clearError,
} = authSlice.actions;

export default authSlice.reducer;
