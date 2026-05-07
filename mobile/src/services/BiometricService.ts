// ═══════════════════════════════════════════════════════════════════════════
// Biometric Service
// ═══════════════════════════════════════════════════════════════════════════

import * as LocalAuthentication from 'expo-local-authentication';
import { storageService } from './StorageService';

export type BiometricType = 'faceId' | 'touchId' | 'fingerprint';

class BiometricService {
    async checkAvailability(): Promise<BiometricType | null> {
        const hasHardware = await LocalAuthentication.hasHardwareAsync();
        if (!hasHardware) return null;

        const isEnrolled = await LocalAuthentication.isEnrolledAsync();
        if (!isEnrolled) return null;

        const types = await LocalAuthentication.supportedAuthenticationTypesAsync();
        if (types.includes(LocalAuthentication.AuthenticationType.FACIAL_RECOGNITION)) {
            return 'faceId';
        }
        if (types.includes(LocalAuthentication.AuthenticationType.FINGERPRINT)) {
            return 'fingerprint';
        }
        return null;
    }

    async authenticate(reason: string): Promise<boolean> {
        try {
            const result = await LocalAuthentication.authenticateAsync({
                promptMessage: reason,
                disableDeviceFallback: false,
                cancelLabel: 'Cancel',
            });
            return result.success;
        } catch {
            return false;
        }
    }

    async enable(token: string): Promise<void> {
        await storageService.setBiometricToken(token);
        await storageService.setBiometricEnabled(true);
    }

    async disable(): Promise<void> {
        await storageService.clearBiometricToken();
        await storageService.setBiometricEnabled(false);
    }

    async getStoredToken(): Promise<string | null> {
        return storageService.getBiometricToken();
    }

    async isEnabled(): Promise<boolean> {
        return storageService.isBiometricEnabled();
    }
}

export const biometricService = new BiometricService();
