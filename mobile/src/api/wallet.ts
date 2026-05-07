// ═══════════════════════════════════════════════════════════════════════════
// Wallet API
// ═══════════════════════════════════════════════════════════════════════════

import apiClient from './client';
import { ENDPOINTS } from '@constants/api';
import type {
    Balance,
    DepositAddress,
    WithdrawRequest,
    Transaction,
    PaginatedResponse,
} from '../types/index';

export async function getBalances(): Promise<{
    spot: Balance[];
    futures: Balance;
}> {
    const { data } = await apiClient.get<{ spot: Balance[]; futures: Balance }>(
        ENDPOINTS.WALLET.BALANCES,
    );
    return data;
}

export async function getDepositAddress(
    currency: string,
    network: string,
): Promise<DepositAddress> {
    const { data } = await apiClient.get<DepositAddress>(
        ENDPOINTS.WALLET.DEPOSIT_ADDRESS,
        { params: { currency, network } },
    );
    return data;
}

export async function requestWithdrawal(
    request: WithdrawRequest,
): Promise<{ id: string; status: string }> {
    const { data } = await apiClient.post<{ id: string; status: string }>(
        ENDPOINTS.WALLET.WITHDRAW,
        request,
    );
    return data;
}

interface TransactionFilters {
    currency?: string;
    startTime?: string;
    endTime?: string;
    limit?: number;
    offset?: number;
}

export async function getDepositHistory(
    filters: TransactionFilters = {},
): Promise<PaginatedResponse<Transaction>> {
    const { data } = await apiClient.get<PaginatedResponse<Transaction>>(
        ENDPOINTS.WALLET.DEPOSITS,
        { params: filters },
    );
    return data;
}

export async function getWithdrawalHistory(
    filters: TransactionFilters = {},
): Promise<PaginatedResponse<Transaction>> {
    const { data } = await apiClient.get<PaginatedResponse<Transaction>>(
        ENDPOINTS.WALLET.WITHDRAWALS,
        { params: filters },
    );
    return data;
}

export async function getTransactionHistory(
    filters: TransactionFilters = {},
): Promise<PaginatedResponse<Transaction>> {
    const { data } = await apiClient.get<PaginatedResponse<Transaction>>(
        ENDPOINTS.WALLET.TRANSACTIONS,
        { params: filters },
    );
    return data;
}
