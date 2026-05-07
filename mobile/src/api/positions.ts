// ═══════════════════════════════════════════════════════════════════════════
// Positions API
// ═══════════════════════════════════════════════════════════════════════════

import apiClient from './client';
import { ENDPOINTS } from '@constants/api';
import type {
    Order,
    Position,
    MarginInfo,
    Transaction,
    PaginatedResponse,
} from '../types/index';

export async function getPositions(): Promise<Position[]> {
    const { data } = await apiClient.get<Position[]>(ENDPOINTS.POSITIONS.BASE);
    return data;
}

export async function getPosition(
    symbol: string,
): Promise<Position | null> {
    try {
        const { data } = await apiClient.get<Position>(
            ENDPOINTS.POSITIONS.BY_SYMBOL(symbol),
        );
        return data;
    } catch {
        return null;
    }
}

export async function closePosition(symbol: string): Promise<Order> {
    const { data } = await apiClient.post<Order>(
        ENDPOINTS.POSITIONS.CLOSE(symbol),
    );
    return data;
}

export async function getMarginInfo(symbol: string): Promise<MarginInfo> {
    const { data } = await apiClient.get<MarginInfo>(
        ENDPOINTS.POSITIONS.MARGIN_INFO(symbol),
    );
    return data;
}

interface FundingHistoryFilters {
    symbol?: string;
    startTime?: string;
    endTime?: string;
    limit?: number;
    offset?: number;
}

export async function getFundingFeeHistory(
    filters: FundingHistoryFilters = {},
): Promise<PaginatedResponse<Transaction>> {
    const { data } = await apiClient.get<PaginatedResponse<Transaction>>(
        ENDPOINTS.POSITIONS.FUNDING_HISTORY,
        { params: filters },
    );
    return data;
}
