// ═══════════════════════════════════════════════════════════════════════════
// Login Screen
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback, useState } from 'react';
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
import { useAuth } from '@hooks/useAuth';
import { useBiometric } from '@hooks/useBiometric';
import Input from '@components/common/Input';
import Button from '@components/common/Button';
import { useRouter } from 'expo-router';
type LoginNav = NativeStackNavigationProp<AuthStackParamList, 'Login'>;

function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email);
}

export default function LoginScreen(): React.JSX.Element {
  const { colors, spacing, typography } = useTheme();
  const insets = useSafeAreaInsets();
  const navigation = useNavigation<LoginNav>();
  const { login, isLoading, error, requiresTwoFA, tempToken, dismissError } = useAuth();
  const { isAvailable, isEnabled, biometricType, authenticate } = useBiometric();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [localErrors, setLocalErrors] = useState<{ email?: string; password?: string }>({});

  // Navigate to 2FA when required
  React.useEffect(() => {
    if (requiresTwoFA && tempToken) {
      navigation.navigate('TwoFA', { tempToken });
    }
  }, [requiresTwoFA, tempToken, navigation]);
 const router = useRouter();
  const validate = useCallback((): boolean => {
    const errs: typeof localErrors = {};
    if (!email.trim()) errs.email = 'Email is required';
    else if (!isValidEmail(email)) errs.email = 'Invalid email format';
    if (!password) errs.password = 'Password is required';
    setLocalErrors(errs);
    return Object.keys(errs).length === 0;
  }, [email, password]);

  const handleLogin = useCallback(async () => {
    console.log('--- SignIn button pressed ---');
    console.log('Email:', email, '| Password entered:', !!password);
    
    if (error) dismissError();
    if (!validate()) {
      console.log('Validation failed:', localErrors);
      return;
    }
    if (isLoading) {
      console.log('Ignored tap (already loading)');
      return;
    }
    
    console.log('Initiating login API call...');
    try {
      await login(email.trim().toLowerCase(), password);
      console.log('Login function completed (check Redux state for success/error)');
    } catch (e) {
      console.log('Login function threw an error:', e);
    }
  }, [email, password, login, validate, error, dismissError, isLoading, localErrors]);

  const handleBiometricLogin = useCallback(async () => {
    const success = await authenticate('Sign in to MyExchange');
    if (success) {
      // Biometric token flow — in a real scenario, stored token
      // would be sent to the backend
      await login(email.trim().toLowerCase(), password);
    }
  }, [authenticate, login, email, password]);

  return (
    <KeyboardAvoidingView
      style={[styles.flex, { backgroundColor: colors.background }]}
      behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
    >
      <ScrollView
        contentContainerStyle={[
          styles.scrollContent,
          { paddingTop: insets.top + 60, paddingHorizontal: spacing.xl },
        ]}
        keyboardShouldPersistTaps="handled"
      >
        {/* Logo / Title */}
        <View style={styles.header}>
          <Text style={[styles.logo, { color: colors.primary }]}>MyExchange</Text>
          <Text style={[styles.subtitle, { color: colors.textSecondary }]}>
            Sign in to your account
          </Text>
        </View>

        {/* Error banner */}
        {error ? (
          <View style={[styles.errorBanner, { backgroundColor: colors.dangerLight }]}>
            <Text style={[styles.errorText, { color: colors.danger }]}>
              {error.toLowerCase().includes('network') || error.toLowerCase().includes('internet')
                ? '⚠️ Cannot reach the server. Check your internet connection or API URL in .env'
                : error}
            </Text>
          </View>
        ) : null}

        {/* Form */}
        <Input
          label="Email"
          placeholder="your@email.com"
          value={email}
          onChangeText={setEmail}
          keyboardType="email-address"
          autoCapitalize="none"
          error={localErrors.email}
          leftIcon={<Ionicons name="mail-outline" size={18} color={colors.textMuted} />}
        />

        <Input
          label="Password"
          placeholder="Enter your password"
          value={password}
          onChangeText={setPassword}
          isSecure
          error={localErrors.password}
          leftIcon={<Ionicons name="lock-closed-outline" size={18} color={colors.textMuted} />}
        />

        <Button
          title="Sign In"
          onPress={handleLogin}
          isLoading={isLoading}
          fullWidth
          variant="primary"
          size="lg"
        />

        {/* Biometric */}
        {isAvailable && isEnabled ? (
          <TouchableOpacity
            style={[styles.bioButton, { borderColor: colors.border }]}
            onPress={handleBiometricLogin}
            activeOpacity={0.7}
          >
            <Ionicons
              name={biometricType === 'faceId' ? 'scan-outline' : 'finger-print'}
              size={24}
              color={colors.primary}
            />
            <Text style={[styles.bioText, { color: colors.textPrimary }]}>
              {biometricType === 'faceId' ? 'Sign in with Face ID' : 'Sign in with Fingerprint'}
            </Text>
          </TouchableOpacity>
        ) : null}

        {/* Footer links */}
        <View style={styles.footer}>
          <TouchableOpacity onPress={() => router.push('/auth/register')}>
            <Text style={[styles.link, { color: colors.primary }]}>Create Account</Text>
          </TouchableOpacity>
        </View>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  scrollContent: { flexGrow: 1 },
  header: { alignItems: 'center', marginBottom: 40 },
  logo: { fontSize: 32, fontWeight: '800', letterSpacing: 1 },
  subtitle: { fontSize: 15, marginTop: 8 },
  errorBanner: { padding: 12, borderRadius: 8, marginBottom: 16 },
  errorText: { fontSize: 13, fontWeight: '500', textAlign: 'center' },
  bioButton: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    borderWidth: 1,
    borderRadius: 12,
    paddingVertical: 14,
    marginTop: 16,
  },
  bioText: { marginLeft: 10, fontSize: 15, fontWeight: '600' },
  footer: { flexDirection: 'row', justifyContent: 'center', marginTop: 24 },
  link: { fontSize: 14, fontWeight: '600' },
});
