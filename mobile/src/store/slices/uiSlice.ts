// ═══════════════════════════════════════════════════════════════════════════
// UI Slice
// ═══════════════════════════════════════════════════════════════════════════

import { createSlice, PayloadAction } from '@reduxjs/toolkit';
import type { Toast } from '../types/index';
import { v4 as uuidv4 } from 'uuid';

interface UIState {
    isBalanceHidden: boolean;
    activeTheme: 'dark' | 'light';
    toasts: Toast[];
}

const initialState: UIState = {
    isBalanceHidden: false,
    activeTheme: 'dark',
    toasts: [],
};

const uiSlice = createSlice({
    name: 'ui',
    initialState,
    reducers: {
        toggleBalanceVisibility(state) {
            state.isBalanceHidden = !state.isBalanceHidden;
        },
        setTheme(state, action: PayloadAction<'dark' | 'light'>) {
            state.activeTheme = action.payload;
        },
        showToast(
            state,
            action: PayloadAction<Omit<Toast, 'id'>>,
        ) {
            const toast: Toast = { ...action.payload, id: uuidv4() };
            state.toasts.push(toast);
            if (state.toasts.length > 3) {
                state.toasts.shift();
            }
        },
        hideToast(state, action: PayloadAction<string>) {
            state.toasts = state.toasts.filter((t) => t.id !== action.payload);
        },
    },
});

export const { toggleBalanceVisibility, setTheme, showToast, hideToast } = uiSlice.actions;
export default uiSlice.reducer;
