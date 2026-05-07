// ═══════════════════════════════════════════════════════════════════════════
// Market Slice
// ═══════════════════════════════════════════════════════════════════════════

import { createSlice, PayloadAction } from '@reduxjs/toolkit';
import type { Ticker, OrderBook, PriceDirection } from '../types/index';

interface MarketState {
    tickers: Record<string, Ticker>;
    orderBooks: Record<string, OrderBook>;
    selectedSymbol: string;
    selectedFuturesSymbol: string;
    isWsConnected: boolean;
    priceDirections: Record<string, PriceDirection>;
}

const initialState: MarketState = {
    tickers: {},
    orderBooks: {},
    selectedSymbol: 'BTCUSDT',
    selectedFuturesSymbol: 'BTCUSDT',
    isWsConnected: false,
    priceDirections: {},
};

const marketSlice = createSlice({
    name: 'market',
    initialState,
    reducers: {
        updateTicker(state, action: PayloadAction<{ symbol: string; ticker: Ticker }>) {
            const { symbol, ticker } = action.payload;
            const existing = state.tickers[symbol];
            if (existing) {
                const oldPrice = parseFloat(existing.lastPrice);
                const newPrice = parseFloat(ticker.lastPrice);
                if (newPrice > oldPrice) state.priceDirections[symbol] = 'up';
                else if (newPrice < oldPrice) state.priceDirections[symbol] = 'down';
                else state.priceDirections[symbol] = null;
            }
            state.tickers[symbol] = ticker;
        },
        updateOrderBook(state, action: PayloadAction<{ symbol: string; orderBook: OrderBook }>) {
            state.orderBooks[action.payload.symbol] = action.payload.orderBook;
        },
        setSelectedSymbol(state, action: PayloadAction<string>) {
            state.selectedSymbol = action.payload;
        },
        setSelectedFuturesSymbol(state, action: PayloadAction<string>) {
            state.selectedFuturesSymbol = action.payload;
        },
        setWsConnected(state, action: PayloadAction<boolean>) {
            state.isWsConnected = action.payload;
        },
        initializeTickers(state, action: PayloadAction<Ticker[]>) {
            action.payload.forEach((t) => {
                state.tickers[t.symbol] = t;
            });
        },
    },
});

export const {
    updateTicker,
    updateOrderBook,
    setSelectedSymbol,
    setSelectedFuturesSymbol,
    setWsConnected,
    initializeTickers,
} = marketSlice.actions;

export default marketSlice.reducer;
