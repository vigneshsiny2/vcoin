// ═══════════════════════════════════════════════════════════════════════════
// WebSocket Constants
// ═══════════════════════════════════════════════════════════════════════════

/** Channel name builders — must match websocket-service naming */
export const WS_CHANNELS = {
    orderBook: (symbol: string): string => `orderbook:${symbol}`,
    ticker: (symbol: string): string => `ticker:${symbol}`,
    trades: (symbol: string): string => `trades:${symbol}`,
    allTickers: 'ticker:all',
    userOrders: (userId: string): string => `user:orders:${userId}`,
    userPositions: (userId: string): string => `user:positions:${userId}`,
    userBalance: (userId: string): string => `user:balance:${userId}`,
    userNotifications: (userId: string): string => `user:notifications:${userId}`,
} as const;

/** Inbound WebSocket message types */
export const WS_MESSAGE_TYPES = {
    AUTH: 'auth',
    SUBSCRIBE: 'subscribe_response',
    UNSUBSCRIBE: 'unsubscribe_response',
    PING: 'ping',
    PONG: 'pong',
    ERROR: 'error',
    TICKER: 'ticker',
    ORDER_BOOK: 'orderbook',
    TRADE: 'trade',
    ORDER_ACCEPTED: 'order.accepted',
    ORDER_FILLED: 'order.filled',
    ORDER_PARTIALLY_FILLED: 'order.partially_filled',
    ORDER_CANCELLED: 'order.cancelled',
    ORDER_REJECTED: 'order.rejected',
    POSITION_UPDATED: 'position.updated',
    POSITION_CLOSED: 'position.closed',
    BALANCE_UPDATED: 'balance.updated',
    MARGIN_CALL: 'margin.call',
    LIQUIDATION: 'liquidation',
} as const;

/** WebSocket connection config */
export const WS_CONFIG = {
    PING_INTERVAL_MS: 30_000,
    RECONNECT_BASE_DELAY_MS: 1_000,
    RECONNECT_MAX_DELAY_MS: 30_000,
    MAX_RECONNECT_ATTEMPTS: 10,
    AUTH_TIMEOUT_MS: 30_000,
} as const;
