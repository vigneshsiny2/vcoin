// ═══════════════════════════════════════════════════════════════════════════
// WebSocket Types
// ═══════════════════════════════════════════════════════════════════════════

import type { PriceLevel } from './market';

export interface WebSocketMessage {
    type: string;
    channel: string;
    data: unknown;
    timestamp: number;
}

export interface WSAuthMessage {
    method: 'auth';
    params: { token: string };
    id: string;
}

export interface WSSubscribeMessage {
    method: 'subscribe' | 'unsubscribe';
    params: string[];
    id: string;
}

export interface WSSubscribeResponse {
    id: string;
    result: string[];
    error: WSError | null;
}

export interface WSError {
    code: number;
    message: string;
}

export interface OrderBookUpdate {
    symbol: string;
    bids: [string, string][];
    asks: [string, string][];
    lastUpdateId: number;
}

export interface TickerUpdate {
    symbol: string;
    lastPrice: string;
    bidPrice: string;
    askPrice: string;
    volume24h: string;
    priceChange24h: string;
    priceChangePercent24h: string;
    high24h: string;
    low24h: string;
}

export interface WSTickerMessage extends WebSocketMessage {
    data: TickerUpdate;
}

export interface WSOrderBookMessage extends WebSocketMessage {
    data: OrderBookUpdate;
}
