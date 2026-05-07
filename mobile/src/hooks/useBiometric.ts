import { useEffect, useState, useCallback } from 'react';
import { biometricService, BiometricType } from '@services/BiometricService';

export function useBiometric() {
    const [isAvailable, setIsAvailable] = useState(false);
    const [biometricType, setBiometricType] = useState<BiometricType | null>(null);
    const [isEnabled, setIsEnabled] = useState(false);

    useEffect(() => {
        const init = async (): Promise<void> => {
            const type = await biometricService.checkAvailability();
            setIsAvailable(type !== null);
            setBiometricType(type);
            const enabled = await biometricService.isEnabled();
            setIsEnabled(enabled);
        };
        init();
    }, []);

    const authenticate = useCallback(
        (reason: string) => biometricService.authenticate(reason),
        [],
    );

    const enable = useCallback(async (token: string): Promise<void> => {
        await biometricService.enable(token);
        setIsEnabled(true);
    }, []);

    const disable = useCallback(async (): Promise<void> => {
        await biometricService.disable();
        setIsEnabled(false);
    }, []);

    return { isAvailable, biometricType, isEnabled, authenticate, enable, disable };
}
