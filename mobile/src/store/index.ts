// ═══════════════════════════════════════════════════════════════════════════
// Redux Store
// ═══════════════════════════════════════════════════════════════════════════

import { configureStore } from '@reduxjs/toolkit';
import { useDispatch, useSelector } from 'react-redux';
import type { TypedUseSelectorHook } from 'react-redux';
import authReducer from './slices/authSlice';
import marketReducer from './slices/marketSlice';
import orderReducer from './slices/orderSlice';
import positionReducer from './slices/positionSlice';
import balanceReducer from './slices/balanceSlice';
import uiReducer from './slices/uiSlice';
import notificationReducer from './slices/notificationSlice';

export const store = configureStore({
    reducer: {
        auth: authReducer,
        market: marketReducer,
        orders: orderReducer,
        positions: positionReducer,
        balances: balanceReducer,
        ui: uiReducer,
        notifications: notificationReducer,
    },
    middleware: (getDefaultMiddleware) =>
        getDefaultMiddleware({
            serializableCheck: {
                // Ignore non-serializable tokens in auth
                ignoredActions: ['auth/loginSuccess', 'auth/restoreAuth'],
            },
        }),
});

export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;

export const useAppDispatch: () => AppDispatch = useDispatch;
export const useAppSelector: TypedUseSelectorHook<RootState> = useSelector;
