import { useCallback, useEffect, useMemo } from 'react';
import { useAppDispatch, useAppSelector } from '@store/index';
import { fetchBalancesThunk, updateBalanceFromWS } from '@store/slices/balanceSlice';
import { useWebSocket } from './useWebSocket';
import { WS_CHANNELS } from '@constants/websocket';
import type { Balance } from '../types/index';

export function useBalance() {
    const dispatch = useAppDispatch();
    const userId = useAppSelector((s) => s.auth.user?.id);
    const { spotBalances, futuresBalance, totalUsdValue, isLoading } =
        useAppSelector((s) => s.balances);

    const channels = useMemo(
        () => (userId ? [WS_CHANNELS.userBalance(userId)] : []),
        [userId],
    );

    const handleMessage = useCallback(
        (_type: string, data: unknown) => {
            dispatch(updateBalanceFromWS(data as Balance));
        },
        [dispatch],
    );

    useWebSocket(channels, handleMessage);

    useEffect(() => {
        dispatch(fetchBalancesThunk());
    }, [dispatch]);

    const getBalance = useCallback(
        (currency: string): Balance | null =>
            spotBalances.find((b) => b.currency === currency) ?? null,
        [spotBalances],
    );

    return { spotBalances, futuresBalance, totalUsdValue, isLoading, getBalance };
}
