// ═══════════════════════════════════════════════════════════════════════════
// Wallet Types
// ═══════════════════════════════════════════════════════════════════════════

export interface Balance {
    currency: string;
    available: string;
    locked: string;
    total: string;
    usdValue: string;
}

export interface DepositAddress {
    currency: string;
    network: string;
    address: string;
    minDeposit: string;
    requiredConfirmations: number;
}

export interface WithdrawRequest {
    currency: string;
    network: string;
    amount: string;
    toAddress: string;
    twoFACode: string;
}

export type TransactionType =
    | 'deposit'
    | 'withdrawal'
    | 'trade'
    | 'fee'
    | 'funding_fee'
    | 'liquidation'
    | 'staking';

export type TransactionStatus =
    | 'pending'
    | 'confirmed'
    | 'completed'
    | 'failed'
    | 'rejected';

export interface Transaction {
    id: string;
    type: TransactionType;
    currency: string;
    amount: string;
    status: TransactionStatus;
    txHash: string | null;
    fee: string | null;
    toAddress: string | null;
    fromAddress: string | null;
    network: string | null;
    createdAt: string;
    confirmedAt: string | null;
}

export interface WithdrawWhitelistAddress {
    id: string;
    currency: string;
    network: string;
    address: string;
    label: string;
    isActive: boolean;
    createdAt: string;
}
