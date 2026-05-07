// ═══════════════════════════════════════════════════════════════════════════
// Notification Slice
// ═══════════════════════════════════════════════════════════════════════════

import { createSlice, PayloadAction } from '@reduxjs/toolkit';
import type { AppNotification } from '../types/index';

interface NotificationState {
    notifications: AppNotification[];
    unreadCount: number;
}

const initialState: NotificationState = {
    notifications: [],
    unreadCount: 0,
};

const notificationSlice = createSlice({
    name: 'notifications',
    initialState,
    reducers: {
        addNotification(state, action: PayloadAction<AppNotification>) {
            state.notifications.unshift(action.payload);
            if (!action.payload.isRead) {
                state.unreadCount += 1;
            }
        },
        markAsRead(state, action: PayloadAction<string>) {
            const notif = state.notifications.find((n) => n.id === action.payload);
            if (notif && !notif.isRead) {
                notif.isRead = true;
                state.unreadCount = Math.max(0, state.unreadCount - 1);
            }
        },
        markAllRead(state) {
            state.notifications.forEach((n) => {
                n.isRead = true;
            });
            state.unreadCount = 0;
        },
        clearNotifications(state) {
            state.notifications = [];
            state.unreadCount = 0;
        },
    },
});

export const { addNotification, markAsRead, markAllRead, clearNotifications } =
    notificationSlice.actions;
export default notificationSlice.reducer;
