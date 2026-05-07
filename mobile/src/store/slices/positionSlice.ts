// ═══════════════════════════════════════════════════════════════════════════
// Position Slice
// ═══════════════════════════════════════════════════════════════════════════

import { createSlice, createAsyncThunk, PayloadAction } from '@reduxjs/toolkit';
import type { Position } from '../types/index';
import * as positionsAPI from '@api/positions';

interface PositionState {
    positions: Position[];
    isLoading: boolean;
    closingPositionSymbol: string | null;
}

const initialState: PositionState = {
    positions: [],
    isLoading: false,
    closingPositionSymbol: null,
};

export const fetchPositionsThunk = createAsyncThunk('positions/fetch', async () => {
    return positionsAPI.getPositions();
});

export const closePositionThunk = createAsyncThunk(
    'positions/close',
    async (symbol: string, { rejectWithValue }) => {
        try {
            await positionsAPI.closePosition(symbol);
            return symbol;
        } catch (error: unknown) {
            const message = error instanceof Error ? error.message : 'Close failed';
            return rejectWithValue(message);
        }
    },
);

const positionSlice = createSlice({
    name: 'positions',
    initialState,
    reducers: {
        updatePositionFromWS(state, action: PayloadAction<Position>) {
            const pos = action.payload;
            if (pos.status === 'closed' || pos.status === 'liquidated') {
                state.positions = state.positions.filter((p) => p.id !== pos.id);
            } else {
                const idx = state.positions.findIndex((p) => p.id === pos.id);
                if (idx !== -1) {
                    state.positions[idx] = pos;
                } else {
                    state.positions.unshift(pos);
                }
            }
        },
        setPositions(state, action: PayloadAction<Position[]>) {
            state.positions = action.payload;
        },
        removePosition(state, action: PayloadAction<string>) {
            state.positions = state.positions.filter((p) => p.id !== action.payload);
        },
        setClosingSymbol(state, action: PayloadAction<string | null>) {
            state.closingPositionSymbol = action.payload;
        },
    },
    extraReducers: (builder) => {
        builder.addCase(fetchPositionsThunk.pending, (state) => {
            state.isLoading = true;
        });
        builder.addCase(fetchPositionsThunk.fulfilled, (state, action) => {
            state.positions = action.payload;
            state.isLoading = false;
        });
        builder.addCase(fetchPositionsThunk.rejected, (state) => {
            state.isLoading = false;
        });

        builder.addCase(closePositionThunk.pending, (state, action) => {
            state.closingPositionSymbol = action.meta.arg;
        });
        builder.addCase(closePositionThunk.fulfilled, (state, action) => {
            state.closingPositionSymbol = null;
            state.positions = state.positions.filter((p) => p.symbol !== action.payload);
        });
        builder.addCase(closePositionThunk.rejected, (state) => {
            state.closingPositionSymbol = null;
        });
    },
});

export const { updatePositionFromWS, setPositions, removePosition, setClosingSymbol } =
    positionSlice.actions;
export default positionSlice.reducer;
