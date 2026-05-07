// ═══════════════════════════════════════════════════════════════════════════
// Balance Slice
// ═══════════════════════════════════════════════════════════════════════════

import { createSlice, createAsyncThunk, PayloadAction } from '@reduxjs/toolkit';
import type { Balance } from '../types/index';
import * as walletAPI from '@api/wallet';
import Decimal from 'decimal.js';

interface BalanceState {
    spotBalances: Balance[];
    futuresBalance: Balance | null;
    totalUsdValue: string;
    isLoading: boolean;
}

const initialState: BalanceState = {
    spotBalances: [],
    futuresBalance: null,
    totalUsdValue: '0.00',
    isLoading: false,
};

function calculateTotalUsd(spot: Balance[], futures: Balance | null): string {
    let total = new Decimal(0);
    spot.forEach((b) => {
        total = total.plus(new Decimal(b.usdValue || '0'));
    });
    if (futures) {
        total = total.plus(new Decimal(futures.usdValue || '0'));
    }
    return total.toFixed(2);
}

export const fetchBalancesThunk = createAsyncThunk('balances/fetch', async () => {
    return walletAPI.getBalances();
});

const balanceSlice = createSlice({
    name: 'balances',
    initialState,
    reducers: {
        setBalances(
            state,
            action: PayloadAction<{ spot: Balance[]; futures: Balance }>,
        ) {
            state.spotBalances = action.payload.spot;
            state.futuresBalance = action.payload.futures;
            state.totalUsdValue = calculateTotalUsd(
                action.payload.spot,
                action.payload.futures,
            );
        },
        updateBalanceFromWS(state, action: PayloadAction<Balance>) {
            const balance = action.payload;
            const idx = state.spotBalances.findIndex((b) => b.currency === balance.currency);
            if (idx !== -1) {
                state.spotBalances[idx] = balance;
            } else {
                state.spotBalances.push(balance);
            }
            state.totalUsdValue = calculateTotalUsd(state.spotBalances, state.futuresBalance);
        },
        setTotalUsdValue(state, action: PayloadAction<string>) {
            state.totalUsdValue = action.payload;
        },
    },
    extraReducers: (builder) => {
        builder.addCase(fetchBalancesThunk.pending, (state) => {
            state.isLoading = true;
        });
        builder.addCase(fetchBalancesThunk.fulfilled, (state, action) => {
            state.spotBalances = action.payload.spot;
            state.futuresBalance = action.payload.futures;
            state.totalUsdValue = calculateTotalUsd(
                action.payload.spot,
                action.payload.futures,
            );
            state.isLoading = false;
        });
        builder.addCase(fetchBalancesThunk.rejected, (state) => {
            state.isLoading = false;
        });
    },
});

export const { setBalances, updateBalanceFromWS, setTotalUsdValue } = balanceSlice.actions;
export default balanceSlice.reducer;
