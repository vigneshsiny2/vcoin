// ═══════════════════════════════════════════════════════════════════════════
// Storage Key Constants
// ═══════════════════════════════════════════════════════════════════════════

/** Keys stored in expo-secure-store (encrypted) */
export const STORAGE_KEYS = {
    ACCESS_TOKEN: 'access_token',
    REFRESH_TOKEN: 'refresh_token',
    USER: 'user_data',
    DEVICE_ID: 'device_id',
    BIOMETRIC_ENABLED: 'biometric_enabled',
    BIOMETRIC_TOKEN: 'biometric_token',
} as const;

/** Keys stored in AsyncStorage (non-sensitive) */
export const ASYNC_STORAGE_KEYS = {
    THEME: 'app_theme',
    BALANCE_HIDDEN: 'balance_hidden',
    FAVORITE_SYMBOLS: 'favorite_symbols',
    NOTIFICATION_SETTINGS: 'notification_settings',
} as const;
