// ═══════════════════════════════════════════════════════════════════════════
// Market Types
// ═══════════════════════════════════════════════════════════════════════════

export interface Ticker {
    symbol: string;
    lastPrice: string;
    bidPrice: string;
    askPrice: string;
    volume24h: string;
    priceChange24h: string;
    priceChangePercent24h: string;
    high24h: string;
    low24h: string;
    timestamp: number;
}

export interface PriceLevel {
    price: string;
    quantity: string;
}

export interface OrderBook {
    symbol: string;
    bids: PriceLevel[];
    asks: PriceLevel[];
    lastUpdateId: number;
    timestamp: number;
}

export interface Kline {
    openTime: number;
    open: string;
    high: string;
    low: string;
    close: string;
    volume: string;
    closeTime: number;
}

export type KlineInterval = '1m' | '5m' | '15m' | '1h' | '4h' | '1d';
export type PriceDirection = 'up' | 'down' | null;
