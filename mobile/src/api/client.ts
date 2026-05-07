// ═══════════════════════════════════════════════════════════════════════════
// Axios Client — Interceptors + Token Refresh Mutex
// ═══════════════════════════════════════════════════════════════════════════

import axios, {
    AxiosError,
    AxiosInstance,
    AxiosRequestConfig,
    InternalAxiosRequestConfig,
} from 'axios';
import { API_BASE_URL, API_TIMEOUT, ENDPOINTS } from '@constants/api';
import { storageService } from '@services/StorageService';
import type { AuthTokens, APIError } from '../types/index';

// ── Custom config with retry flag ───────────────────────────────────────

interface RetryableConfig extends InternalAxiosRequestConfig {
    _retry?: boolean;
}

// ── Token refresh mutex ─────────────────────────────────────────────────

let isRefreshing = false;
let failedQueue: Array<{
    resolve: (token: string) => void;
    reject: (error: unknown) => void;
}> = [];

function processQueue(error: unknown, token: string | null): void {
    failedQueue.forEach((prom) => {
        if (error) {
            prom.reject(error);
        } else if (token) {
            prom.resolve(token);
        }
    });
    failedQueue = [];
}

// ── Logout dispatcher (set externally by Redux store wiring) ──────────

type LogoutDispatcher = () => void;
type ToastDispatcher = (message: string) => void;

let dispatchLogout: LogoutDispatcher | null = null;
let dispatchToast: ToastDispatcher | null = null;

export function setAuthDispatcher(logout: LogoutDispatcher): void {
    dispatchLogout = logout;
}

export function setToastDispatcher(toast: ToastDispatcher): void {
    dispatchToast = toast;
}

// ── Create client ───────────────────────────────────────────────────────

const apiClient: AxiosInstance = axios.create({
    baseURL: API_BASE_URL,
    timeout: API_TIMEOUT,
    headers: {
        'Content-Type': 'application/json',
        Accept: 'application/json',
    },
});

// ── Request interceptor ─────────────────────────────────────────────────

apiClient.interceptors.request.use(
    async (config: InternalAxiosRequestConfig) => {
        const token = await storageService.getAccessToken();
        if (token) {
            config.headers.Authorization = `Bearer ${token}`;
        }
        const deviceId = await storageService.getOrCreateDeviceId();
        config.headers['X-Device-ID'] = deviceId;

        if (__DEV__) {
            console.log(`→ ${config.method?.toUpperCase()} ${config.url}`);
        }
        return config;
    },
    (error: AxiosError) => Promise.reject(error),
);

// ── Response interceptor — 401 handling + token refresh ─────────────────

apiClient.interceptors.response.use(
    (response) => response,
    async (error: AxiosError<APIError>) => {
        const originalRequest = error.config as RetryableConfig | undefined;

        // ── Network error (no response) ───────────────────────────────────
        if (!error.response) {
            if (dispatchToast) {
                dispatchToast('No internet connection');
            }
            return Promise.reject(error);
        }

        // ── 401 Unauthorized — attempt token refresh ──────────────────────
        if (error.response.status === 401 && originalRequest) {
            // Already retried → force logout
            if (originalRequest._retry) {
                processQueue(error, null);
                await storageService.clearAuthData();
                if (dispatchLogout) dispatchLogout();
                return Promise.reject(error);
            }

            originalRequest._retry = true;

            // If a refresh is already in progress, queue this request
            if (isRefreshing) {
                return new Promise<string>((resolve, reject) => {
                    failedQueue.push({ resolve, reject });
                }).then((newToken) => {
                    if (originalRequest.headers) {
                        originalRequest.headers.Authorization = `Bearer ${newToken}`;
                    }
                    return apiClient(originalRequest);
                });
            }

            isRefreshing = true;

            try {
                const refreshToken = await storageService.getRefreshToken();
                if (!refreshToken) throw new Error('No refresh token');

                const { data } = await axios.post<AuthTokens>(
                    `${API_BASE_URL}${ENDPOINTS.AUTH.REFRESH}`,
                    { refreshToken },
                );

                await storageService.setAccessToken(data.accessToken);
                await storageService.setRefreshToken(data.refreshToken);

                processQueue(null, data.accessToken);

                if (originalRequest.headers) {
                    originalRequest.headers.Authorization = `Bearer ${data.accessToken}`;
                }
                return apiClient(originalRequest);
            } catch (refreshError) {
                processQueue(refreshError, null);
                await storageService.clearAuthData();
                if (dispatchLogout) dispatchLogout();
                return Promise.reject(refreshError);
            } finally {
                isRefreshing = false;
            }
        }

        if (__DEV__) {
            console.error(
                `← ${error.response.status} ${originalRequest?.url}`,
                error.response.data,
            );
        }

        return Promise.reject(error);
    },
);

export default apiClient;
