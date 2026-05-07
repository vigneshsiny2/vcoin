// ═══════════════════════════════════════════════════════════════════════════
// useWebSocket Hook
// ═══════════════════════════════════════════════════════════════════════════

import { useEffect, useRef } from 'react';
import { useAppSelector, useAppDispatch } from '@store/index';
import { setWsConnected } from '@store/slices/marketSlice';
import { wsService } from '@services/WebSocketService';
import { WS_BASE_URL } from '@constants/api';

export function useWebSocket(
    channels: string[],
    onMessage?: (type: string, data: unknown) => void,
): { isConnected: boolean } {
    const dispatch = useAppDispatch();
    const token = useAppSelector((s) => s.auth.tokens?.accessToken);
    const isConnected = useAppSelector((s) => s.market.isWsConnected);
    const onMessageRef = useRef(onMessage);
    onMessageRef.current = onMessage;

    // Connect + authenticate
    useEffect(() => {
        if (!token) return;

        wsService.connect(WS_BASE_URL, token);

        const offConnected = wsService.on('connected', () => {
            dispatch(setWsConnected(true));
        });
        const offDisconnected = wsService.on('disconnected', () => {
            dispatch(setWsConnected(false));
        });

        return () => {
            offConnected();
            offDisconnected();
        };
    }, [token, dispatch]);

    // Subscribe to channels
    useEffect(() => {
        if (channels.length === 0) return;

        wsService.subscribe(channels);

        // Register per-channel handlers
        const cleanups: Array<() => void> = [];
        channels.forEach((channel) => {
            const off = wsService.on(channel, (data: unknown) => {
                onMessageRef.current?.(channel, data);
            });
            cleanups.push(off);
        });

        return () => {
            wsService.unsubscribe(channels);
            cleanups.forEach((off) => off());
        };
    }, [channels.join(',')]); // eslint-disable-line react-hooks/exhaustive-deps

    return { isConnected };
}
