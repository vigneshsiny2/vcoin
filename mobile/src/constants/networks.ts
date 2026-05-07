// ═══════════════════════════════════════════════════════════════════════════
// Network Constants
// ═══════════════════════════════════════════════════════════════════════════

interface NetworkConfig {
    id: string;
    label: string;
    currency: string;
    minDeposit: string;
    minWithdrawal: string;
    withdrawalFee: string;
    confirmations: number;
}

export const SUPPORTED_NETWORKS: Record<string, NetworkConfig[]> = {
    BTC: [
        {
            id: 'bitcoin',
            label: 'Bitcoin (BTC)',
            currency: 'BTC',
            minDeposit: '0.0001',
            minWithdrawal: '0.001',
            withdrawalFee: '0.0005',
            confirmations: 3,
        },
    ],
    ETH: [
        {
            id: 'erc20',
            label: 'Ethereum (ERC-20)',
            currency: 'ETH',
            minDeposit: '0.01',
            minWithdrawal: '0.01',
            withdrawalFee: '0.005',
            confirmations: 12,
        },
    ],
    USDT: [
        {
            id: 'erc20',
            label: 'Ethereum (ERC-20)',
            currency: 'USDT',
            minDeposit: '10',
            minWithdrawal: '20',
            withdrawalFee: '15',
            confirmations: 12,
        },
        {
            id: 'trc20',
            label: 'Tron (TRC-20)',
            currency: 'USDT',
            minDeposit: '1',
            minWithdrawal: '1',
            withdrawalFee: '1',
            confirmations: 20,
        },
    ],
    BNB: [
        {
            id: 'bep20',
            label: 'BNB Smart Chain (BEP-20)',
            currency: 'BNB',
            minDeposit: '0.01',
            minWithdrawal: '0.01',
            withdrawalFee: '0.001',
            confirmations: 15,
        },
    ],
};
