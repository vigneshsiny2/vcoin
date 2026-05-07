import { useCallback, useEffect, useMemo } from 'react';
import Decimal from 'decimal.js';
import { useAppDispatch, useAppSelector } from '@store/index';
import { fetchPositionsThunk, updatePositionFromWS } from '@store/slices/positionSlice';
import { useWebSocket } from './useWebSocket';
import { WS_CHANNELS } from '@constants/websocket';
import type { Position } from '../types/index';

export function usePositions() {
    const dispatch = useAppDispatch();
    const userId = useAppSelector((s) => s.auth.user?.id);
    const { positions, isLoading } = useAppSelector((s) => s.positions);

    const channels = useMemo(
        () => (userId ? [WS_CHANNELS.userPositions(userId)] : []),
        [userId],
    );

    const handleMessage = useCallback(
        (_type: string, data: unknown) => {
            dispatch(updatePositionFromWS(data as Position));
        },
        [dispatch],
    );

    useWebSocket(channels, handleMessage);

    useEffect(() => {
        dispatch(fetchPositionsThunk());
    }, [dispatch]);

    const totalUnrealizedPnl = useMemo(() => {
        let total = new Decimal(0);
        positions.forEach((p) => {
            total = total.plus(new Decimal(p.unrealizedPnl || '0'));
        });
        return total.toFixed(2);
    }, [positions]);

    return { positions, totalUnrealizedPnl, isLoading };
}
