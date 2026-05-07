import { useCallback, useMemo } from 'react';
import { useAppDispatch, useAppSelector } from '@store/index';
import { updateOrderBook } from '@store/slices/marketSlice';
import { useWebSocket } from './useWebSocket';
import { WS_CHANNELS } from '@constants/websocket';
import type { OrderBook } from '../types/index';

export function useOrderBook(symbol: string): { orderBook: OrderBook | null } {
    const dispatch = useAppDispatch();
    const orderBook = useAppSelector((s) => s.market.orderBooks[symbol] ?? null);
    const channels = useMemo(() => [WS_CHANNELS.orderBook(symbol)], [symbol]);

    const handleMessage = useCallback(
        (_type: string, data: unknown) => {
            dispatch(updateOrderBook({ symbol, orderBook: data as OrderBook }));
        },
        [dispatch, symbol],
    );

    useWebSocket(channels, handleMessage);
    return { orderBook };
}
