// ═══════════════════════════════════════════════════════════════════════════
// API Constants
// ═══════════════════════════════════════════════════════════════════════════

export const API_BASE_URL: string =
    process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080';

export const WS_BASE_URL: string =
    process.env.EXPO_PUBLIC_WS_URL ?? 'ws://localhost:8085/ws';

export const API_TIMEOUT = 15_000;

export const ENDPOINTS = {
    // ── Auth ──────────────────────────────────────────────────────────────
    AUTH: {
        LOGIN: '/auth/login',
        REGISTER: '/auth/register',
        LOGIN_2FA: '/auth/login/2fa',
        REFRESH: '/auth/refresh',
        LOGOUT: '/auth/logout',
        LOGOUT_ALL: '/auth/logout-all',
        SESSIONS: '/auth/sessions',
        SETUP_2FA: '/auth/2fa/setup',
        ENABLE_2FA: '/auth/2fa/enable',
        DISABLE_2FA: '/auth/2fa/disable',
        CHANGE_PASSWORD: '/auth/password/change',
    },

    // ── Market ────────────────────────────────────────────────────────────
    MARKET: {
        TICKERS: '/market/tickers',
        TICKER: (symbol: string): string => `/market/ticker/${symbol}`,
        ORDER_BOOK: (symbol: string): string => `/market/orderbook/${symbol}`,
        RECENT_TRADES: (symbol: string): string => `/market/trades/${symbol}`,
        KLINES: (symbol: string): string => `/market/klines/${symbol}`,
    },

    // ── Orders ────────────────────────────────────────────────────────────
    ORDERS: {
        BASE: '/orders',
        BY_ID: (id: string): string => `/orders/${id}`,
        FILLS: (id: string): string => `/orders/${id}/fills`,
    },

    // ── Positions + Risk ──────────────────────────────────────────────────
    POSITIONS: {
        BASE: '/positions',
        BY_SYMBOL: (symbol: string): string => `/positions/${symbol}`,
        CLOSE: (symbol: string): string => `/positions/${symbol}/close`,
        MARGIN_INFO: (symbol: string): string => `/risk/margin/${symbol}`,
        FUNDING_RATE: (symbol: string): string => `/risk/funding-rate/${symbol}`,
        FUNDING_HISTORY: '/risk/funding-history',
    },

    // ── Wallet ────────────────────────────────────────────────────────────
    WALLET: {
        BALANCES: '/wallet/balances',
        DEPOSIT_ADDRESS: '/wallet/deposit/address',
        WITHDRAW: '/wallet/withdraw',
        DEPOSITS: '/wallet/deposits',
        WITHDRAWALS: '/wallet/withdrawals',
        TRANSACTIONS: '/wallet/transactions',
    },

    // ── Price Alerts ──────────────────────────────────────────────────────
    ALERTS: {
        BASE: '/alerts',
        BY_ID: (id: string): string => `/alerts/${id}`,
    },
} as const;
