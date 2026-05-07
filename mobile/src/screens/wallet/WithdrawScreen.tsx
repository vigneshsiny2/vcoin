// ═══════════════════════════════════════════════════════════════════════════
// Withdraw Screen
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback, useMemo, useState } from 'react';
import {
  View,
  Text,
  TouchableOpacity,
  StyleSheet,
  ScrollView,
  KeyboardAvoidingView,
  Platform,
} from 'react-native';
import Decimal from 'decimal.js';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Ionicons } from '@expo/vector-icons';
import type { NativeStackScreenProps } from '@react-navigation/native-stack';
import type { WalletStackParamList } from '@navigation/types';
import { useTheme } from '@theme/index';
import { useAppDispatch } from '@store/index';
import { showToast } from '@store/slices/uiSlice';
import { useBalance } from '@hooks/useBalance';
import { SUPPORTED_NETWORKS } from '@constants/networks';
import * as walletAPI from '@api/wallet';
import Input from '@components/common/Input';
import Button from '@components/common/Button';
import BottomSheet from '@components/common/BottomSheet';

type Props = NativeStackScreenProps<WalletStackParamList, 'Withdraw'>;

export default function WithdrawScreen({ route, navigation }: Props): React.JSX.Element {
  const currency = route.params?.currency ?? 'BTC';
  const { colors, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const dispatch = useAppDispatch();
  const { getBalance } = useBalance();

  const networks = useMemo(() => SUPPORTED_NETWORKS[currency] ?? [], [currency]);
  const [selectedNetwork, setSelectedNetwork] = useState(networks[0]?.id ?? '');
  const [address, setAddress] = useState('');
  const [amount, setAmount] = useState('');
  const [twoFACode, setTwoFACode] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [showConfirm, setShowConfirm] = useState(false);

  const balance = useMemo(() => getBalance(currency), [getBalance, currency]);
  const currentNet = useMemo(
    () => networks.find((n) => n.id === selectedNetwork),
    [networks, selectedNetwork],
  );

  const fee = currentNet?.withdrawalFee ?? '0';
  const netAmount = useMemo(() => {
    try {
      const a = new Decimal(amount || '0');
      const f = new Decimal(fee);
      const result = a.minus(f);
      return result.isPositive() ? result.toFixed(8) : '0';
    } catch {
      return '0';
    }
  }, [amount, fee]);

  const handleSubmit = useCallback(() => {
    if (!address.trim()) {
      dispatch(showToast({ message: 'Address is required', type: 'error', duration: 2000 }));
      return;
    }
    if (!amount || parseFloat(amount) <= 0) {
      dispatch(showToast({ message: 'Enter a valid amount', type: 'error', duration: 2000 }));
      return;
    }
    setShowConfirm(true);
  }, [address, amount, dispatch]);

  const handleConfirm = useCallback(async () => {
    setShowConfirm(false);
    setIsLoading(true);
    try {
      await walletAPI.requestWithdrawal({
        currency,
        network: selectedNetwork,
        amount,
        toAddress: address.trim(),
        twoFACode,
      });
      dispatch(showToast({ message: 'Withdrawal submitted!', type: 'success', duration: 3000 }));
      navigation.goBack();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : 'Withdrawal failed';
      dispatch(showToast({ message: msg, type: 'error', duration: 3000 }));
    } finally {
      setIsLoading(false);
    }
  }, [currency, selectedNetwork, amount, address, twoFACode, dispatch, navigation]);

  return (
    <KeyboardAvoidingView
      style={[styles.flex, { backgroundColor: colors.background }]}
      behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
    >
      <ScrollView
        contentContainerStyle={{
          paddingTop: insets.top + 10,
          paddingHorizontal: spacing.xl,
          paddingBottom: 40,
        }}
        keyboardShouldPersistTaps="handled"
      >
        {/* Back */}
        <TouchableOpacity onPress={() => navigation.goBack()} style={styles.backBtn}>
          <Ionicons name="arrow-back" size={24} color={colors.textPrimary} />
          <Text style={[styles.screenTitle, { color: colors.textPrimary }]}>
            Withdraw {currency}
          </Text>
        </TouchableOpacity>

        {/* Network selector */}
        <Text style={[styles.label, { color: colors.textSecondary }]}>Network</Text>
        <View style={styles.networkRow}>
          {networks.map((net) => (
            <TouchableOpacity
              key={net.id}
              style={[
                styles.networkChip,
                {
                  backgroundColor:
                    selectedNetwork === net.id ? colors.primaryLight : colors.surfaceVariant,
                  borderColor: selectedNetwork === net.id ? colors.primary : colors.border,
                },
              ]}
              onPress={() => setSelectedNetwork(net.id)}
            >
              <Text
                style={{
                  color: selectedNetwork === net.id ? colors.primary : colors.textSecondary,
                  fontSize: 13,
                  fontWeight: '600',
                }}
              >
                {net.label}
              </Text>
            </TouchableOpacity>
          ))}
        </View>

        <Input
          label="Recipient Address"
          placeholder="Enter wallet address"
          value={address}
          onChangeText={setAddress}
          autoCapitalize="none"
        />

        <Input
          label="Amount"
          placeholder="0.00"
          value={amount}
          onChangeText={setAmount}
          keyboardType="decimal-pad"
          helperText={`Available: ${balance?.available ?? '0'} ${currency}`}
        />

        <Input
          label="2FA Code"
          placeholder="Enter authenticator code"
          value={twoFACode}
          onChangeText={setTwoFACode}
          keyboardType="number-pad"
        />

        {/* Fee + Net */}
        <View style={[styles.infoBox, { backgroundColor: colors.surface }]}>
          <View style={styles.infoRow}>
            <Text style={{ color: colors.textMuted, fontSize: 13 }}>Network Fee</Text>
            <Text style={{ color: colors.textPrimary, fontSize: 13 }}>{fee} {currency}</Text>
          </View>
          <View style={styles.infoRow}>
            <Text style={{ color: colors.textMuted, fontSize: 13 }}>You'll Receive</Text>
            <Text style={{ color: colors.primary, fontSize: 14, fontWeight: '700' }}>
              {netAmount} {currency}
            </Text>
          </View>
        </View>

        <Button
          title="Withdraw"
          onPress={handleSubmit}
          isLoading={isLoading}
          fullWidth
          variant="danger"
          size="lg"
        />

        {/* Confirm sheet */}
        <BottomSheet
          isVisible={showConfirm}
          onClose={() => setShowConfirm(false)}
          title="Confirm Withdrawal"
          snapPoints={[0.5]}
        >
          <View style={{ gap: 12, paddingBottom: 24 }}>
            <View style={styles.confirmRow}>
              <Text style={{ color: colors.textMuted }}>Currency</Text>
              <Text style={{ color: colors.textPrimary, fontWeight: '600' }}>{currency}</Text>
            </View>
            <View style={styles.confirmRow}>
              <Text style={{ color: colors.textMuted }}>Network</Text>
              <Text style={{ color: colors.textPrimary }}>{currentNet?.label}</Text>
            </View>
            <View style={styles.confirmRow}>
              <Text style={{ color: colors.textMuted }}>Address</Text>
              <Text style={{ color: colors.textPrimary, fontSize: 11 }} numberOfLines={1}>
                {address}
              </Text>
            </View>
            <View style={styles.confirmRow}>
              <Text style={{ color: colors.textMuted }}>Amount</Text>
              <Text style={{ color: colors.textPrimary }}>{amount} {currency}</Text>
            </View>
            <View style={styles.confirmRow}>
              <Text style={{ color: colors.textMuted }}>Fee</Text>
              <Text style={{ color: colors.textMuted }}>{fee} {currency}</Text>
            </View>
            <View style={styles.confirmRow}>
              <Text style={{ color: colors.textMuted }}>Receive</Text>
              <Text style={{ color: colors.primary, fontWeight: '700' }}>{netAmount} {currency}</Text>
            </View>
            <Button title="Confirm" onPress={handleConfirm} variant="danger" fullWidth size="lg" />
          </View>
        </BottomSheet>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  backBtn: { flexDirection: 'row', alignItems: 'center', marginBottom: 24 },
  screenTitle: { fontSize: 18, fontWeight: '700', marginLeft: 12 },
  label: { fontSize: 13, fontWeight: '500', marginBottom: 8 },
  networkRow: { flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginBottom: 20 },
  networkChip: { paddingHorizontal: 14, paddingVertical: 8, borderRadius: 8, borderWidth: 1 },
  infoBox: { padding: 16, borderRadius: 12, marginBottom: 20, gap: 10 },
  infoRow: { flexDirection: 'row', justifyContent: 'space-between' },
  confirmRow: { flexDirection: 'row', justifyContent: 'space-between' },
});
