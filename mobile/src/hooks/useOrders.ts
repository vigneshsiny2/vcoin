import { useCallback, useEffect, useMemo } from 'react';
import { useAppDispatch, useAppSelector } from '@store/index';
import { fetchOpenOrdersThunk, placeOrderThunk, cancelOrderThunk, updateOrderFromWS } from '@store/slices/orderSlice';
import { useWebSocket } from './useWebSocket';
import { WS_CHANNELS } from '@constants/websocket';
import type { Order, PlaceOrderRequest } from '../types/index';

export function useOrders(symbol?: string) {
    const dispatch = useAppDispatch();
    const userId = useAppSelector((s) => s.auth.user?.id);
    const { openOrders, isLoadingOpen, isPlacingOrder, cancellingOrderId, error } =
        useAppSelector((s) => s.orders);

    const channels = useMemo(
        () => (userId ? [WS_CHANNELS.userOrders(userId)] : []),
        [userId],
    );

    const handleMessage = useCallback(
        (_type: string, data: unknown) => {
            dispatch(updateOrderFromWS(data as Order));
        },
        [dispatch],
    );

    useWebSocket(channels, handleMessage);

    useEffect(() => {
        dispatch(fetchOpenOrdersThunk({ symbol }));
    }, [dispatch, symbol]);

    const placeOrder = useCallback(
        (req: PlaceOrderRequest) => dispatch(placeOrderThunk(req)),
        [dispatch],
    );

    const cancelOrder = useCallback(
        (id: string) => dispatch(cancelOrderThunk(id)),
        [dispatch],
    );

    const filteredOrders = useMemo(
        () => (symbol ? openOrders.filter((o) => o.symbol === symbol) : openOrders),
        [openOrders, symbol],
    );

    return {
        openOrders: filteredOrders,
        isLoading: isLoadingOpen,
        isPlacingOrder,
        cancellingOrderId,
        error,
        placeOrder,
        cancelOrder,
    };
}
