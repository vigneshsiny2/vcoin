// ═══════════════════════════════════════════════════════════════════════════
// useTicker Hook
// ═══════════════════════════════════════════════════════════════════════════

import { useCallback, useMemo } from 'react';
import { useAppDispatch, useAppSelector } from '@store/index';
import { updateTicker } from '@store/slices/marketSlice';
import { useWebSocket } from './useWebSocket';
import { WS_CHANNELS } from '@constants/websocket';
import type { Ticker, PriceDirection } from '../types/index';

export function useTicker(symbol: string): {
    ticker: Ticker | null;
    direction: PriceDirection;
} {
    const dispatch = useAppDispatch();
    const ticker = useAppSelector((s) => s.market.tickers[symbol] ?? null);
    const direction = useAppSelector((s) => s.market.priceDirections[symbol] ?? null);

    const channels = useMemo(() => [WS_CHANNELS.ticker(symbol)], [symbol]);

    const handleMessage = useCallback(
        (_type: string, data: unknown) => {
            dispatch(updateTicker({ symbol, ticker: data as Ticker }));
        },
        [dispatch, symbol],
    );

    useWebSocket(channels, handleMessage);

    return { ticker, direction };
}
