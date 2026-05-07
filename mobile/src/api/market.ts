// ═══════════════════════════════════════════════════════════════════════════
// Market API
// ═══════════════════════════════════════════════════════════════════════════

import apiClient from './client';
import { ENDPOINTS } from '@constants/api';
import type { Ticker, OrderBook, Trade, Kline, KlineInterval } from '../types/index';

export async function getTickers(): Promise<Ticker[]> {
    const { data } = await apiClient.get<Ticker[]>(ENDPOINTS.MARKET.TICKERS);
    return data;
}

export async function getTicker(symbol: string): Promise<Ticker> {
    const { data } = await apiClient.get<Ticker>(ENDPOINTS.MARKET.TICKER(symbol));
    return data;
}

export async function getOrderBook(
    symbol: string,
    limit: number = 10,
): Promise<OrderBook> {
    const { data } = await apiClient.get<OrderBook>(
        ENDPOINTS.MARKET.ORDER_BOOK(symbol),
        { params: { limit } },
    );
    return data;
}

export async function getRecentTrades(
    symbol: string,
    limit: number = 50,
): Promise<Trade[]> {
    const { data } = await apiClient.get<Trade[]>(
        ENDPOINTS.MARKET.RECENT_TRADES(symbol),
        { params: { limit } },
    );
    return data;
}

export async function getKlines(
    symbol: string,
    interval: KlineInterval,
    limit: number = 100,
): Promise<Kline[]> {
    const { data } = await apiClient.get<Kline[]>(
        ENDPOINTS.MARKET.KLINES(symbol),
        { params: { interval, limit } },
    );
    return data;
}
