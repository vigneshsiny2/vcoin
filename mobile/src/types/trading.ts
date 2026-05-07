// ═══════════════════════════════════════════════════════════════════════════
// Trading Types
// ═══════════════════════════════════════════════════════════════════════════

export type MarketType = 'spot' | 'futures';
export type OrderType = 'limit' | 'market' | 'stop_limit' | 'take_profit';
export type OrderSide = 'buy' | 'sell';
export type OrderStatus =
    | 'pending'
    | 'accepted'
    | 'filled'
    | 'partially_filled'
    | 'cancelled'
    | 'rejected'
    | 'expired';
export type MarginType = 'isolated' | 'cross';
export type PositionSide = 'long' | 'short';
export type PositionStatus = 'open' | 'closed' | 'liquidated';

export interface Order {
    id: string;
    userId: string;
    symbol: string;
    marketType: MarketType;
    orderType: OrderType;
    side: OrderSide;
    quantity: string;
    price: string | null;
    stopPrice: string | null;
    filledQuantity: string;
    averageFillPrice: string | null;
    status: OrderStatus;
    fee: string;
    feeCurrency: string;
    fillPrice: string | null;
    clientOrderId: string | null;
    rejectReason: string | null;
    createdAt: string;
    updatedAt: string;
    filledAt: string | null;
}

export interface PlaceOrderRequest {
    symbol: string;
    marketType: MarketType;
    orderType: OrderType;
    side: OrderSide;
    quantity: string;
    price?: string;
    stopPrice?: string;
    leverage?: number;
    marginType?: MarginType;
    clientOrderId?: string;
}

export interface Position {
    id: string;
    userId: string;
    symbol: string;
    side: PositionSide;
    marginType: MarginType;
    leverage: number;
    entryPrice: string;
    quantity: string;
    margin: string;
    unrealizedPnl: string;
    realizedPnl: string;
    liquidationPrice: string;
    maintenanceMargin: string;
    status: PositionStatus;
    openedAt: string;
    closedAt: string | null;
    updatedAt: string;
}

export interface Trade {
    id: string;
    orderId: string;
    symbol: string;
    side: OrderSide;
    quantity: string;
    price: string;
    fee: string;
    feeCurrency: string;
    createdAt: string;
}

export interface MarginInfo {
    symbol: string;
    marginType: MarginType;
    leverage: number;
    positionValue: string;
    initialMargin: string;
    maintenanceMargin: string;
    marginBalance: string;
    unrealizedPnl: string;
    marginRatio: string;
    liquidationPrice: string;
    isAtRisk: boolean;
    isMarginCall: boolean;
    isLiquidatable: boolean;
}
