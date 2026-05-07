// ═══════════════════════════════════════════════════════════════════════════
// WebSocket Service — Singleton with auto-reconnect
// ═══════════════════════════════════════════════════════════════════════════

import { v4 as uuidv4 } from 'uuid';
import { WS_CONFIG } from '@constants/websocket';

type EventHandler = (data: unknown) => void;

class WebSocketService {
    private static instance: WebSocketService;
    private ws: WebSocket | null = null;
    private url = '';
    private authToken: string | null = null;
    private reconnectAttempts = 0;
    private subscriptions: Set<string> = new Set();
    private eventHandlers: Map<string, Set<EventHandler>> = new Map();
    private pingTimer: ReturnType<typeof setInterval> | null = null;
    private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
    private authTimer: ReturnType<typeof setTimeout> | null = null;
    private isIntentionalClose = false;
    private isAuthenticated = false;

    static getInstance(): WebSocketService {
        if (!WebSocketService.instance) {
            WebSocketService.instance = new WebSocketService();
        }
        return WebSocketService.instance;
    }

    // ── Connect ─────────────────────────────────────────────────────────

    connect(url: string, token?: string): void {
        this.url = url;
        if (token) this.authToken = token;
        if (this.ws?.readyState === WebSocket.OPEN) return;

        this.isIntentionalClose = false;
        this.ws = new WebSocket(url);
        this.setupHandlers();
    }

    private setupHandlers(): void {
        if (!this.ws) return;

        this.ws.onopen = (): void => {
            this.reconnectAttempts = 0;
            this.startPing();
            this.startAuthTimeout();

            if (this.authToken) {
                this.send({
                    method: 'auth',
                    params: { token: this.authToken },
                    id: uuidv4(),
                });
            }

            this.emit('connected', {});
        };

        this.ws.onmessage = (event: MessageEvent): void => {
            let msg: { type?: string; channel?: string; data?: unknown; result?: string; error?: unknown };
            try {
                msg = JSON.parse(event.data as string) as typeof msg;
            } catch {
                return;
            }

            const msgType = msg.type ?? '';

            if (msgType === 'auth') {
                if (msg.result === 'success') {
                    this.isAuthenticated = true;
                    if (this.authTimer) {
                        clearTimeout(this.authTimer);
                        this.authTimer = null;
                    }
                    this.resubscribeAll();
                    this.emit('authenticated', msg.data);
                } else {
                    this.emit('auth_error', msg.error);
                }
                return;
            }

            if (msgType === 'pong') return;

            if (msgType === 'error') {
                this.emit('error', msg.data);
                return;
            }

            // Route to handlers by type and channel
            this.emit(msgType, msg.data);
            if (msg.channel) {
                this.emit(msg.channel, msg.data);
            }
        };

        this.ws.onclose = (): void => {
            this.stopPing();
            this.isAuthenticated = false;
            this.emit('disconnected', {});

            if (!this.isIntentionalClose) {
                this.scheduleReconnect();
            }
        };

        this.ws.onerror = (): void => {
            if (__DEV__) console.warn('WebSocket error, closing for reconnect');
            this.ws?.close();
        };
    }

    // ── Reconnect with exponential backoff ──────────────────────────────

    private scheduleReconnect(): void {
        if (this.reconnectAttempts >= WS_CONFIG.MAX_RECONNECT_ATTEMPTS) {
            this.emit('max_reconnect_reached', {});
            return;
        }

        const delay = Math.min(
            WS_CONFIG.RECONNECT_BASE_DELAY_MS * Math.pow(2, this.reconnectAttempts),
            WS_CONFIG.RECONNECT_MAX_DELAY_MS,
        );
        this.reconnectAttempts += 1;

        if (__DEV__) {
            console.log(`WS reconnect #${this.reconnectAttempts} in ${delay}ms`);
        }

        this.reconnectTimer = setTimeout(() => {
            this.connect(this.url, this.authToken ?? undefined);
        }, delay);
    }

    // ── Auth ────────────────────────────────────────────────────────────

    authenticate(token: string): void {
        this.authToken = token;
        if (this.ws?.readyState === WebSocket.OPEN) {
            this.send({
                method: 'auth',
                params: { token },
                id: uuidv4(),
            });
        }
    }

    private startAuthTimeout(): void {
        this.authTimer = setTimeout(() => {
            if (!this.isAuthenticated) {
                if (__DEV__) console.warn('WS auth timeout');
                this.emit('auth_timeout', {});
            }
        }, WS_CONFIG.AUTH_TIMEOUT_MS);
    }

    // ── Subscribe / Unsubscribe ─────────────────────────────────────────

    subscribe(channels: string[]): void {
        channels.forEach((c) => this.subscriptions.add(c));
        if (this.ws?.readyState === WebSocket.OPEN && this.isAuthenticated) {
            this.send({
                method: 'subscribe',
                params: channels,
                id: uuidv4(),
            });
        }
    }

    unsubscribe(channels: string[]): void {
        channels.forEach((c) => this.subscriptions.delete(c));
        if (this.ws?.readyState === WebSocket.OPEN) {
            this.send({
                method: 'unsubscribe',
                params: channels,
                id: uuidv4(),
            });
        }
    }

    private resubscribeAll(): void {
        if (this.subscriptions.size > 0) {
            this.send({
                method: 'subscribe',
                params: Array.from(this.subscriptions),
                id: uuidv4(),
            });
        }
    }

    // ── Event Handlers ──────────────────────────────────────────────────

    on(event: string, handler: EventHandler): () => void {
        if (!this.eventHandlers.has(event)) {
            this.eventHandlers.set(event, new Set());
        }
        this.eventHandlers.get(event)!.add(handler);
        return () => this.off(event, handler);
    }

    off(event: string, handler: EventHandler): void {
        this.eventHandlers.get(event)?.delete(handler);
    }

    private emit(event: string, data: unknown): void {
        this.eventHandlers.get(event)?.forEach((h) => {
            try {
                h(data);
            } catch {
                // Don't let handler errors crash the service
            }
        });
    }

    // ── Ping ────────────────────────────────────────────────────────────

    private startPing(): void {
        this.stopPing();
        this.pingTimer = setInterval(() => {
            this.send({ method: 'ping' });
        }, WS_CONFIG.PING_INTERVAL_MS);
    }

    private stopPing(): void {
        if (this.pingTimer) {
            clearInterval(this.pingTimer);
            this.pingTimer = null;
        }
    }

    // ── Send ────────────────────────────────────────────────────────────

    private send(data: object): void {
        if (this.ws?.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify(data));
        }
    }

    // ── Disconnect ──────────────────────────────────────────────────────

    disconnect(): void {
        this.isIntentionalClose = true;
        this.stopPing();
        if (this.reconnectTimer) {
            clearTimeout(this.reconnectTimer);
            this.reconnectTimer = null;
        }
        if (this.authTimer) {
            clearTimeout(this.authTimer);
            this.authTimer = null;
        }
        this.ws?.close();
        this.ws = null;
        this.isAuthenticated = false;
        this.subscriptions.clear();
    }

    // ── Getters ─────────────────────────────────────────────────────────

    getIsConnected(): boolean {
        return this.ws?.readyState === WebSocket.OPEN;
    }

    getSubscriptions(): string[] {
        return Array.from(this.subscriptions);
    }
}

export const wsService = WebSocketService.getInstance();
