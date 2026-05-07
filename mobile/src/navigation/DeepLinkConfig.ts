// ═══════════════════════════════════════════════════════════════════════════
// Deep Link Configuration
// ═══════════════════════════════════════════════════════════════════════════

import type { LinkingOptions } from '@react-navigation/native';

export const deepLinkConfig: LinkingOptions<ReactNavigation.RootParamList> = {
    prefixes: ['myexchange://', 'https://myexchange.com'],
    config: {
        screens: {
            MainTabs: {
                screens: {
                    Markets: {
                        screens: {
                            Trading: 'trade/:symbol',
                        },
                    },
                    Futures: {
                        screens: {
                            FuturesTrading: 'futures/:symbol',
                        },
                    },
                    Wallet: {
                        screens: {
                            WalletOverview: 'wallet',
                            Deposit: 'deposit/:currency',
                            Withdraw: 'withdraw/:currency',
                        },
                    },
                },
            },
        },
    },
};
