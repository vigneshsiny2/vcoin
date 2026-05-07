// ═══════════════════════════════════════════════════════════════════════════
// Two-Factor Authentication Screen
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback, useEffect, useRef, useState } from 'react';
import {
  View,
  Text,
  TextInput,
  TouchableOpacity,
  StyleSheet,
  KeyboardAvoidingView,
  Platform,
} from 'react-native';
import Animated, {
  useSharedValue,
  useAnimatedStyle,
  withSequence,
  withTiming,
} from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Ionicons } from '@expo/vector-icons';
import type { NativeStackScreenProps } from '@react-navigation/native-stack';
import type { AuthStackParamList } from '@navigation/types';
import { useTheme } from '@theme/index';
import { useAuth } from '@hooks/useAuth';
import Button from '@components/common/Button';
import Input from '@components/common/Input';

type Props = NativeStackScreenProps<AuthStackParamList, 'TwoFA'>;

const CODE_LENGTH = 6;

export default function TwoFAScreen({ route, navigation }: Props): React.JSX.Element {
  const { tempToken } = route.params;
  const { colors, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const { login2FA, isLoading, error } = useAuth();

  const [digits, setDigits] = useState<string[]>(Array(CODE_LENGTH).fill(''));
  const [showBackupInput, setShowBackupInput] = useState(false);
  const [backupCode, setBackupCode] = useState('');
  const inputRefs = useRef<Array<TextInput | null>>([]);
  const shakeX = useSharedValue(0);

  const shakeStyle = useAnimatedStyle(() => ({
    transform: [{ translateX: shakeX.value }],
  }));

  // Shake on error
  useEffect(() => {
    if (error) {
      shakeX.value = withSequence(
        withTiming(-10, { duration: 50 }),
        withTiming(10, { duration: 50 }),
        withTiming(-10, { duration: 50 }),
        withTiming(10, { duration: 50 }),
        withTiming(0, { duration: 50 }),
      );
      // Clear digits on error
      setDigits(Array(CODE_LENGTH).fill(''));
      inputRefs.current[0]?.focus();
    }
  }, [error, shakeX]);

  const handleDigitChange = useCallback(
    (index: number, value: string) => {
      if (value.length > 1) {
        // Handle paste
        const pasted = value.replace(/\D/g, '').slice(0, CODE_LENGTH);
        const newDigits = Array(CODE_LENGTH).fill('');
        pasted.split('').forEach((d, i) => {
          newDigits[i] = d;
        });
        setDigits(newDigits);
        if (pasted.length === CODE_LENGTH) {
          login2FA(tempToken, pasted);
        } else {
          inputRefs.current[pasted.length]?.focus();
        }
        return;
      }

      const newDigits = [...digits];
      newDigits[index] = value;
      setDigits(newDigits);

      if (value && index < CODE_LENGTH - 1) {
        inputRefs.current[index + 1]?.focus();
      }

      // Auto-submit when last digit entered
      if (value && index === CODE_LENGTH - 1) {
        const code = newDigits.join('');
        if (code.length === CODE_LENGTH) {
          login2FA(tempToken, code);
        }
      }
    },
    [digits, login2FA, tempToken],
  );

  const handleKeyPress = useCallback(
    (index: number, key: string) => {
      if (key === 'Backspace' && !digits[index] && index > 0) {
        inputRefs.current[index - 1]?.focus();
        const newDigits = [...digits];
        newDigits[index - 1] = '';
        setDigits(newDigits);
      }
    },
    [digits],
  );

  const handleBackupSubmit = useCallback(() => {
    if (backupCode.trim().length > 0) {
      login2FA(tempToken, backupCode.trim());
    }
  }, [backupCode, login2FA, tempToken]);

  return (
    <KeyboardAvoidingView
      style={[styles.flex, { backgroundColor: colors.background }]}
      behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
    >
      <View style={[styles.container, { paddingTop: insets.top + 20, paddingHorizontal: spacing.xl }]}>
        <TouchableOpacity onPress={() => navigation.goBack()} style={styles.backBtn}>
          <Ionicons name="arrow-back" size={24} color={colors.textPrimary} />
        </TouchableOpacity>

        <Text style={[styles.title, { color: colors.textPrimary }]}>
          Two-Factor Authentication
        </Text>
        <Text style={[styles.subtitle, { color: colors.textSecondary }]}>
          Enter the 6-digit code from your authenticator app
        </Text>

        {error ? (
          <Text style={[styles.errorText, { color: colors.danger }]}>{error}</Text>
        ) : null}

        {showBackupInput ? (
          <>
            <Input
              label="Backup Code"
              placeholder="Enter backup code"
              value={backupCode}
              onChangeText={setBackupCode}
              autoCapitalize="none"
            />
            <Button
              title="Verify"
              onPress={handleBackupSubmit}
              isLoading={isLoading}
              fullWidth
              variant="primary"
              size="lg"
            />
          </>
        ) : (
          <>
            {/* 6 digit inputs */}
            <Animated.View style={[styles.codeRow, shakeStyle]}>
              {digits.map((digit, i) => (
                <TextInput
                  key={i}
                  ref={(ref) => {
                    inputRefs.current[i] = ref;
                  }}
                  style={[
                    styles.digitInput,
                    {
                      backgroundColor: colors.surface,
                      borderColor: digit ? colors.primary : colors.border,
                      color: colors.textPrimary,
                    },
                  ]}
                  value={digit}
                  onChangeText={(v) => handleDigitChange(i, v)}
                  onKeyPress={({ nativeEvent }) => handleKeyPress(i, nativeEvent.key)}
                  keyboardType="number-pad"
                  maxLength={i === 0 ? CODE_LENGTH : 1}
                  selectTextOnFocus
                  autoFocus={i === 0}
                />
              ))}
            </Animated.View>

            {isLoading ? (
              <Text style={[styles.verifying, { color: colors.textSecondary }]}>
                Verifying...
              </Text>
            ) : null}
          </>
        )}

        <TouchableOpacity
          onPress={() => setShowBackupInput((p) => !p)}
          style={styles.backupLink}
        >
          <Text style={{ color: colors.primary, fontSize: 14 }}>
            {showBackupInput ? 'Use authenticator code' : 'Use backup code instead'}
          </Text>
        </TouchableOpacity>
      </View>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  container: { flex: 1 },
  backBtn: { marginBottom: 24 },
  title: { fontSize: 24, fontWeight: '800' },
  subtitle: { fontSize: 14, marginTop: 8, marginBottom: 32, lineHeight: 20 },
  errorText: { fontSize: 13, fontWeight: '500', marginBottom: 16, textAlign: 'center' },
  codeRow: { flexDirection: 'row', justifyContent: 'space-between', marginBottom: 24 },
  digitInput: {
    width: 48,
    height: 56,
    borderWidth: 1.5,
    borderRadius: 12,
    fontSize: 24,
    fontWeight: '700',
    textAlign: 'center',
  },
  verifying: { textAlign: 'center', marginBottom: 16 },
  backupLink: { alignItems: 'center', marginTop: 24 },
});
