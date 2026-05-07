// ═══════════════════════════════════════════════════════════════════════════
// Orders API
// ═══════════════════════════════════════════════════════════════════════════

import apiClient from './client';
import { ENDPOINTS } from '@constants/api';
import type {
    Order,
    PlaceOrderRequest,
    Trade,
    MarketType,
    PaginatedResponse,
} from '../types/index';

export async function placeOrder(
    request: PlaceOrderRequest,
): Promise<Order> {
    const { data } = await apiClient.post<Order>(ENDPOINTS.ORDERS.BASE, request);
    return data;
}

export async function cancelOrder(orderId: string): Promise<void> {
    await apiClient.delete(ENDPOINTS.ORDERS.BY_ID(orderId));
}

export async function getOrder(orderId: string): Promise<Order> {
    const { data } = await apiClient.get<Order>(ENDPOINTS.ORDERS.BY_ID(orderId));
    return data;
}

export async function getOpenOrders(
    symbol?: string,
    marketType?: MarketType,
): Promise<Order[]> {
    const { data } = await apiClient.get<Order[]>(ENDPOINTS.ORDERS.BASE, {
        params: {
            status: 'accepted',
            symbol,
            marketType,
        },
    });
    return data;
}

interface OrderHistoryFilters {
    symbol?: string;
    marketType?: MarketType;
    startTime?: string;
    endTime?: string;
    limit?: number;
    offset?: number;
}

export async function getOrderHistory(
    filters: OrderHistoryFilters = {},
): Promise<PaginatedResponse<Order>> {
    const { data } = await apiClient.get<PaginatedResponse<Order>>(
        ENDPOINTS.ORDERS.BASE,
        { params: { ...filters, status: 'filled,cancelled,rejected,expired' } },
    );
    return data;
}

export async function getOrderFills(orderId: string): Promise<Trade[]> {
    const { data } = await apiClient.get<Trade[]>(ENDPOINTS.ORDERS.FILLS(orderId));
    return data;
}
