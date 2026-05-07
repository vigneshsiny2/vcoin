// ═══════════════════════════════════════════════════════════════════════════
// Navigation — Type Definitions
// ═══════════════════════════════════════════════════════════════════════════

export type AuthStackParamList = {
    Splash: undefined;
    Login: undefined;
    Register: undefined;
    ForgotPassword: undefined;
    TwoFA: { tempToken: string };
    BiometricSetup: undefined;
};

export type MainTabParamList = {
    Home: undefined;
    Markets: undefined;
    Futures: undefined;
    Wallet: undefined;
    Profile: undefined;
};

export type HomeStackParamList = {
    HomeScreen: undefined;
    Notifications: undefined;
};

export type MarketsStackParamList = {
    MarketsList: undefined;
    Trading: { symbol: string };
    OrderDetail: { orderId: string };
};

export type FuturesStackParamList = {
    FuturesList: undefined;
    FuturesTrading: { symbol: string };
};

export type WalletStackParamList = {
    WalletOverview: undefined;
    Deposit: { currency?: string };
    Withdraw: { currency?: string };
    TransactionHistory: undefined;
};

export type ProfileStackParamList = {
    ProfileOverview: undefined;
    Security: undefined;
    Sessions: undefined;
    KYC: undefined;
    PriceAlerts: undefined;
    Settings: undefined;
};
