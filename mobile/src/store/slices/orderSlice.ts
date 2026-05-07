// ═══════════════════════════════════════════════════════════════════════════
// Order Slice
// ═══════════════════════════════════════════════════════════════════════════

import { createSlice, createAsyncThunk, PayloadAction } from '@reduxjs/toolkit';
import type { Order, PlaceOrderRequest, MarketType } from '../types/index';
import * as ordersAPI from '@api/orders';

interface OrderState {
    openOrders: Order[];
    orderHistory: Order[];
    isLoadingOpen: boolean;
    isLoadingHistory: boolean;
    isPlacingOrder: boolean;
    cancellingOrderId: string | null;
    error: string | null;
}

const initialState: OrderState = {
    openOrders: [],
    orderHistory: [],
    isLoadingOpen: false,
    isLoadingHistory: false,
    isPlacingOrder: false,
    cancellingOrderId: null,
    error: null,
};

const TERMINAL_STATUSES = new Set(['filled', 'cancelled', 'rejected', 'expired']);

// ── Async Thunks ────────────────────────────────────────────────────────

export const fetchOpenOrdersThunk = createAsyncThunk(
    'orders/fetchOpen',
    async (params: { symbol?: string; marketType?: MarketType } = {}) => {
        return ordersAPI.getOpenOrders(params.symbol, params.marketType);
    },
);

export const fetchOrderHistoryThunk = createAsyncThunk(
    'orders/fetchHistory',
    async (filters: Parameters<typeof ordersAPI.getOrderHistory>[0] = {}) => {
        return ordersAPI.getOrderHistory(filters);
    },
);

export const placeOrderThunk = createAsyncThunk(
    'orders/place',
    async (request: PlaceOrderRequest, { rejectWithValue }) => {
        try {
            return await ordersAPI.placeOrder(request);
        } catch (error: unknown) {
            const message = error instanceof Error ? error.message : 'Order placement failed';
            return rejectWithValue(message);
        }
    },
);

export const cancelOrderThunk = createAsyncThunk(
    'orders/cancel',
    async (orderId: string, { rejectWithValue }) => {
        try {
            await ordersAPI.cancelOrder(orderId);
            return orderId;
        } catch (error: unknown) {
            const message = error instanceof Error ? error.message : 'Cancel failed';
            return rejectWithValue(message);
        }
    },
);

// ── Slice ───────────────────────────────────────────────────────────────

const orderSlice = createSlice({
    name: 'orders',
    initialState,
    reducers: {
        updateOrderFromWS(state, action: PayloadAction<Order>) {
            const order = action.payload;
            const idx = state.openOrders.findIndex((o) => o.id === order.id);

            if (TERMINAL_STATUSES.has(order.status)) {
                // Move to history
                if (idx !== -1) state.openOrders.splice(idx, 1);
                const histIdx = state.orderHistory.findIndex((o) => o.id === order.id);
                if (histIdx !== -1) {
                    state.orderHistory[histIdx] = order;
                } else {
                    state.orderHistory.unshift(order);
                }
            } else if (idx !== -1) {
                state.openOrders[idx] = order;
            } else {
                state.openOrders.unshift(order);
            }
        },
        setOpenOrders(state, action: PayloadAction<Order[]>) {
            state.openOrders = action.payload;
        },
        setOrderHistory(state, action: PayloadAction<Order[]>) {
            state.orderHistory = action.payload;
        },
        setCancellingOrderId(state, action: PayloadAction<string | null>) {
            state.cancellingOrderId = action.payload;
        },
        clearError(state) {
            state.error = null;
        },
    },
    extraReducers: (builder) => {
        builder.addCase(fetchOpenOrdersThunk.pending, (state) => {
            state.isLoadingOpen = true;
        });
        builder.addCase(fetchOpenOrdersThunk.fulfilled, (state, action) => {
            state.openOrders = action.payload;
            state.isLoadingOpen = false;
        });
        builder.addCase(fetchOpenOrdersThunk.rejected, (state) => {
            state.isLoadingOpen = false;
        });

        builder.addCase(fetchOrderHistoryThunk.pending, (state) => {
            state.isLoadingHistory = true;
        });
        builder.addCase(fetchOrderHistoryThunk.fulfilled, (state, action) => {
            state.orderHistory = action.payload.data;
            state.isLoadingHistory = false;
        });
        builder.addCase(fetchOrderHistoryThunk.rejected, (state) => {
            state.isLoadingHistory = false;
        });

        builder.addCase(placeOrderThunk.pending, (state) => {
            state.isPlacingOrder = true;
            state.error = null;
        });
        builder.addCase(placeOrderThunk.fulfilled, (state, action) => {
            state.isPlacingOrder = false;
            state.openOrders.unshift(action.payload);
        });
        builder.addCase(placeOrderThunk.rejected, (state, action) => {
            state.isPlacingOrder = false;
            state.error = (action.payload as string) ?? 'Order failed';
        });

        builder.addCase(cancelOrderThunk.pending, (state, action) => {
            state.cancellingOrderId = action.meta.arg;
        });
        builder.addCase(cancelOrderThunk.fulfilled, (state, action) => {
            state.cancellingOrderId = null;
            state.openOrders = state.openOrders.filter((o) => o.id !== action.payload);
        });
        builder.addCase(cancelOrderThunk.rejected, (state) => {
            state.cancellingOrderId = null;
        });
    },
});

export const {
    updateOrderFromWS,
    setOpenOrders,
    setOrderHistory,
    setCancellingOrderId,
    clearError,
} = orderSlice.actions;

export default orderSlice.reducer;
