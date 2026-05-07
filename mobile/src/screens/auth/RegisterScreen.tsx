// ═══════════════════════════════════════════════════════════════════════════
// Register Screen
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback, useMemo, useState } from 'react';
import {
  View,
  Text,
  TouchableOpacity,
  StyleSheet,
  KeyboardAvoidingView,
  Platform,
  ScrollView,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Ionicons } from '@expo/vector-icons';
import type { NativeStackNavigationProp } from '@react-navigation/native-stack';
import { useNavigation } from '@react-navigation/native';
import type { AuthStackParamList } from '@navigation/types';
import { useTheme } from '@theme/index';
import * as authAPI from '@api/auth';
import { storageService } from '@services/StorageService';
import { useAppDispatch } from '@store/index';
import { loginSuccess } from '@store/slices/authSlice';
import Input from '@components/common/Input';
import Button from '@components/common/Button';

type RegNav = NativeStackNavigationProp<AuthStackParamList, 'Register'>;

interface PasswordStrength {
  score: number;
  label: string;
  color: string;
}

function checkStrength(pw: string, dangerColor: string, warningColor: string, successColor: string): PasswordStrength {
  let score = 0;
  if (pw.length >= 8) score++;
  if (/[A-Z]/.test(pw)) score++;
  if (/[a-z]/.test(pw)) score++;
  if (/[0-9]/.test(pw)) score++;
  if (/[^A-Za-z0-9]/.test(pw)) score++;

  if (score <= 2) return { score, label: 'Weak', color: dangerColor };
  if (score <= 3) return { score, label: 'Medium', color: warningColor };
  return { score, label: 'Strong', color: successColor };
}

export default function RegisterScreen(): React.JSX.Element {
  const { colors, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const navigation = useNavigation<RegNav>();
  const dispatch = useAppDispatch();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [referralCode, setReferralCode] = useState('');
  const [showReferral, setShowReferral] = useState(false);
  const [termsAccepted, setTermsAccepted] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [localErrors, setLocalErrors] = useState<Record<string, string>>({});

  const strength = useMemo(
    () => checkStrength(password, colors.danger, colors.warning, colors.success),
    [password, colors],
  );

  const validate = useCallback((): boolean => {
    const errs: Record<string, string> = {};
    if (!email.trim()) errs.email = 'Email is required';
    else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) errs.email = 'Invalid email';
    if (password.length < 8) errs.password = 'Minimum 8 characters';
    if (password !== confirmPassword) errs.confirmPassword = 'Passwords do not match';
    setLocalErrors(errs);
    return Object.keys(errs).length === 0;
  }, [email, password, confirmPassword]);

  const handleRegister = useCallback(async () => {
    console.log('--- SignUp button pressed ---');
    console.log('Email:', email, '| Referral (optional):', referralCode);
    console.log('Terms checked?', termsAccepted);
    
    if (!validate()) {
      console.log('Validation failed:', localErrors);
      return;
    }
    if (isLoading) {
      console.log('Ignored tap (already loading)');
      return;
    }
    
    console.log('Initiating register API call...');
    setIsLoading(true);
    setError(null);
    try {
      const { tokens, user } = await authAPI.register(
        email.trim().toLowerCase(),
        password,
        referralCode.trim() || undefined,
      );
      console.log('✅ Registration API call SUCCESS! Received user:', user.email);
      await storageService.setAccessToken(tokens.accessToken);
      await storageService.setRefreshToken(tokens.refreshToken);
      await storageService.setUser(user);
      dispatch(loginSuccess({ tokens, user }));
      console.log('User state updated in Redux, registration finished');
    } catch (e: unknown) {
      console.log('❌ Registration API call FAILED:', e);
      setError(e instanceof Error ? e.message : 'Registration failed');
    } finally {
      setIsLoading(false);
    }
  }, [email, password, referralCode, validate, dispatch]);

  return (
    <KeyboardAvoidingView
      style={[styles.flex, { backgroundColor: colors.background }]}
      behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
    >
      <ScrollView
        contentContainerStyle={[
          styles.scrollContent,
          { paddingTop: insets.top + 20, paddingHorizontal: spacing.xl },
        ]}
        keyboardShouldPersistTaps="handled"
      >
        {/* Back button */}
        <TouchableOpacity onPress={() => navigation.goBack()} style={styles.backBtn}>
          <Ionicons name="arrow-back" size={24} color={colors.textPrimary} />
        </TouchableOpacity>

        <Text style={[styles.title, { color: colors.textPrimary }]}>Create Account</Text>
        <Text style={[styles.subtitle, { color: colors.textSecondary }]}>
          Start trading crypto today
        </Text>

        {error ? (
          <View style={[styles.errorBanner, { backgroundColor: colors.dangerLight }]}>
            <Text style={{ color: colors.danger, fontSize: 13 }}>
              {error.toLowerCase().includes('network') || error.toLowerCase().includes('internet')
                ? '⚠️ Cannot reach the server. Check your internet connection or API URL in .env'
                : error}
            </Text>
          </View>
        ) : null}

        <Input
          label="Email"
          placeholder="your@email.com"
          value={email}
          onChangeText={setEmail}
          keyboardType="email-address"
          error={localErrors.email}
        />

        <Input
          label="Password"
          placeholder="Create a strong password"
          value={password}
          onChangeText={setPassword}
          isSecure
          error={localErrors.password}
        />

        {/* Password strength bar */}
        {password.length > 0 ? (
          <View style={styles.strengthRow}>
            <View style={[styles.strengthBar, { backgroundColor: colors.surfaceVariant }]}>
              <View
                style={[
                  styles.strengthFill,
                  {
                    backgroundColor: strength.color,
                    width: `${(strength.score / 5) * 100}%`,
                  },
                ]}
              />
            </View>
            <Text style={[styles.strengthLabel, { color: strength.color }]}>
              {strength.label}
            </Text>
          </View>
        ) : null}

        <Input
          label="Confirm Password"
          placeholder="Repeat your password"
          value={confirmPassword}
          onChangeText={setConfirmPassword}
          isSecure
          error={localErrors.confirmPassword}
        />

        {/* Referral toggle */}
        <TouchableOpacity
          onPress={() => setShowReferral((p) => !p)}
          style={styles.referralToggle}
        >
          <Text style={{ color: colors.primary, fontSize: 13 }}>
            {showReferral ? 'Hide referral code' : 'Have a referral code?'}
          </Text>
        </TouchableOpacity>

        {showReferral ? (
          <Input
            label="Referral Code"
            placeholder="Optional"
            value={referralCode}
            onChangeText={setReferralCode}
          />
        ) : null}

        {/* Terms checkbox */}
        <TouchableOpacity
          style={styles.termsRow}
          onPress={() => setTermsAccepted((p) => !p)}
          activeOpacity={0.7}
        >
          <Ionicons
            name={termsAccepted ? 'checkbox' : 'square-outline'}
            size={22}
            color={termsAccepted ? colors.primary : colors.textMuted}
          />
          <Text style={[styles.termsText, { color: colors.textSecondary }]}>
            I agree to the Terms of Service and Privacy Policy
          </Text>
        </TouchableOpacity>

        <Button
          title="Create Account"
          onPress={handleRegister}
          isLoading={isLoading}
          isDisabled={!termsAccepted}
          fullWidth
          variant="primary"
          size="lg"
        />

        <View style={styles.footer}>
          <Text style={{ color: colors.textSecondary, fontSize: 14 }}>
            Already have an account?{' '}
          </Text>
          <TouchableOpacity onPress={() => navigation.goBack()}>
            <Text style={{ color: colors.primary, fontWeight: '600', fontSize: 14 }}>
              Sign In
            </Text>
          </TouchableOpacity>
        </View>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  scrollContent: { flexGrow: 1, paddingBottom: 40 },
  backBtn: { marginBottom: 20 },
  title: { fontSize: 28, fontWeight: '800' },
  subtitle: { fontSize: 15, marginTop: 4, marginBottom: 28 },
  errorBanner: { padding: 12, borderRadius: 8, marginBottom: 16 },
  strengthRow: { flexDirection: 'row', alignItems: 'center', marginBottom: 12, marginTop: -4 },
  strengthBar: { flex: 1, height: 4, borderRadius: 2, marginRight: 8 },
  strengthFill: { height: '100%', borderRadius: 2 },
  strengthLabel: { fontSize: 12, fontWeight: '600' },
  referralToggle: { marginBottom: 12 },
  termsRow: { flexDirection: 'row', alignItems: 'center', marginBottom: 24 },
  termsText: { flex: 1, marginLeft: 8, fontSize: 13, lineHeight: 18 },
  footer: { flexDirection: 'row', justifyContent: 'center', marginTop: 24 },
});
