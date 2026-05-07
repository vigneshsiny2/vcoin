// ═══════════════════════════════════════════════════════════════════════════
// Auth Types
// ═══════════════════════════════════════════════════════════════════════════

export interface AuthTokens {
    accessToken: string;
    refreshToken: string;
    expiresIn: number;
}

export type KYCStatus = 'pending' | 'approved' | 'rejected' | 'none';
export type KYCLevel = 'level1' | 'level2' | 'level3';

export interface User {
    id: string;
    email: string;
    phone: string | null;
    kycStatus: KYCStatus;
    kycLevel: KYCLevel;
    isActive: boolean;
    isFrozen: boolean;
    referralCode: string;
    createdAt: string;
}

export interface TwoFASetup {
    secret: string;
    qrCodeUrl: string;
    backupCodes: string[];
}

export interface Session {
    id: string;
    deviceName: string;
    deviceType: string;
    ipAddress: string;
    location: string;
    lastActiveAt: string;
    isCurrent: boolean;
}

/** Discriminated union for login result */
export interface LoginResponse {
    requiresTwoFA: false;
    tokens: AuthTokens;
    user: User;
}

export interface LoginTwoFARequired {
    requiresTwoFA: true;
    tempToken: string;
}

export type LoginResult = LoginResponse | LoginTwoFARequired;
