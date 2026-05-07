// ═══════════════════════════════════════════════════════════════════════════
// Notification Types
// ═══════════════════════════════════════════════════════════════════════════

export type NotificationType =
    | 'order.filled'
    | 'order.cancelled'
    | 'liquidation'
    | 'deposit.confirmed'
    | 'withdrawal.approved'
    | 'price.alert'
    | 'margin.call';

export interface AppNotification {
    id: string;
    type: NotificationType;
    title: string;
    body: string;
    data: Record<string, string>;
    isRead: boolean;
    createdAt: string;
}

export interface PushNotificationData {
    type: NotificationType;
    orderId?: string;
    symbol?: string;
    currency?: string;
    amount?: string;
}
