// ═══════════════════════════════════════════════════════════════════════════
// Trading Constants
// ═══════════════════════════════════════════════════════════════════════════

import type { KlineInterval, SelectOption } from '../types/index';

export const SUPPORTED_SYMBOLS: readonly string[] = [
    'BTCUSDT',
    'ETHUSDT',
    'BNBUSDT',
] as const;

export const FUTURES_SYMBOLS: readonly string[] = [
    'BTCUSDT',
    'ETHUSDT',
] as const;

export const KLINE_INTERVALS: readonly KlineInterval[] = [
    '1m', '5m', '15m', '1h', '4h', '1d',
] as const;

export const LEVERAGE_OPTIONS: readonly number[] = [
    1, 2, 3, 5, 10, 20, 25, 50, 75, 100, 125,
] as const;

export const ORDER_PERCENTAGE_OPTIONS: readonly SelectOption[] = [
    { label: '25%', value: '0.25' },
    { label: '50%', value: '0.50' },
    { label: '75%', value: '0.75' },
    { label: '100%', value: '1.00' },
] as const;

export const ORDER_BOOK_LEVELS = 10;
export const DEFAULT_LEVERAGE = 10;
export const MAX_LEVERAGE = 125;

interface SymbolConfig {
    baseAsset: string;
    quoteAsset: string;
    pricePrecision: number;
    quantityPrecision: number;
    minQuantity: string;
}

export const SYMBOL_CONFIG: Record<string, SymbolConfig> = {
    BTCUSDT: {
        baseAsset: 'BTC',
        quoteAsset: 'USDT',
        pricePrecision: 2,
        quantityPrecision: 5,
        minQuantity: '0.00001',
    },
    ETHUSDT: {
        baseAsset: 'ETH',
        quoteAsset: 'USDT',
        pricePrecision: 2,
        quantityPrecision: 4,
        minQuantity: '0.0001',
    },
    BNBUSDT: {
        baseAsset: 'BNB',
        quoteAsset: 'USDT',
        pricePrecision: 2,
        quantityPrecision: 3,
        minQuantity: '0.001',
    },
};
