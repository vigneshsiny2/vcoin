// ═══════════════════════════════════════════════════════════════════════════
// Deposit Screen
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  View,
  Text,
  TouchableOpacity,
  StyleSheet,
  ScrollView,
  ActivityIndicator,
} from 'react-native';
import * as Clipboard from 'expo-clipboard';
import { Ionicons } from '@expo/vector-icons';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import type { NativeStackScreenProps } from '@react-navigation/native-stack';
import type { WalletStackParamList } from '@navigation/types';
import { useTheme } from '@theme/index';
import { useAppDispatch } from '@store/index';
import { showToast } from '@store/slices/uiSlice';
import { SUPPORTED_NETWORKS } from '@constants/networks';
import * as walletAPI from '@api/wallet';
import type { DepositAddress } from '../types/index';

type Props = NativeStackScreenProps<WalletStackParamList, 'Deposit'>;

export default function DepositScreen({ route, navigation }: Props): React.JSX.Element {
  const currency = route.params?.currency ?? 'BTC';
  const { colors, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const dispatch = useAppDispatch();

  const networks = useMemo(() => SUPPORTED_NETWORKS[currency] ?? [], [currency]);
  const [selectedNetwork, setSelectedNetwork] = useState(networks[0]?.id ?? '');
  const [depositAddr, setDepositAddr] = useState<DepositAddress | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    const fetch = async (): Promise<void> => {
      setIsLoading(true);
      try {
        const addr = await walletAPI.getDepositAddress(currency, selectedNetwork);
        setDepositAddr(addr);
      } catch {
        dispatch(showToast({ message: 'Failed to load address', type: 'error', duration: 3000 }));
      } finally {
        setIsLoading(false);
      }
    };
    if (selectedNetwork) fetch();
  }, [currency, selectedNetwork, dispatch]);

  const handleCopy = useCallback(async () => {
    if (depositAddr) {
      await Clipboard.setStringAsync(depositAddr.address);
      dispatch(showToast({ message: 'Address copied!', type: 'success', duration: 2000 }));
    }
  }, [depositAddr, dispatch]);

  const currentNet = useMemo(
    () => networks.find((n) => n.id === selectedNetwork),
    [networks, selectedNetwork],
  );

  return (
    <View style={[styles.flex, { backgroundColor: colors.background }]}>
      <ScrollView
        contentContainerStyle={{
          paddingTop: insets.top + 10,
          paddingHorizontal: spacing.xl,
          paddingBottom: 40,
        }}
      >
        {/* Back */}
        <TouchableOpacity onPress={() => navigation.goBack()} style={styles.backBtn}>
          <Ionicons name="arrow-back" size={24} color={colors.textPrimary} />
          <Text style={[styles.screenTitle, { color: colors.textPrimary }]}>
            Deposit {currency}
          </Text>
        </TouchableOpacity>

        {/* Network selector */}
        <Text style={[styles.label, { color: colors.textSecondary }]}>Select Network</Text>
        <View style={styles.networkRow}>
          {networks.map((net) => (
            <TouchableOpacity
              key={net.id}
              style={[
                styles.networkChip,
                {
                  backgroundColor:
                    selectedNetwork === net.id ? colors.primaryLight : colors.surfaceVariant,
                  borderColor:
                    selectedNetwork === net.id ? colors.primary : colors.border,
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

        {/* Address */}
        {isLoading ? (
          <View style={styles.loadCenter}>
            <ActivityIndicator color={colors.primary} size="large" />
          </View>
        ) : depositAddr ? (
          <>
            {/* Address box */}
            <View style={[styles.addrBox, { backgroundColor: colors.surface, borderColor: colors.border }]}>
              <Text style={[styles.addrText, { color: colors.textPrimary }]} selectable>
                {depositAddr.address}
              </Text>
            </View>

            <TouchableOpacity
              style={[styles.copyBtn, { backgroundColor: colors.primary }]}
              onPress={handleCopy}
            >
              <Ionicons name="copy-outline" size={16} color={colors.textInverse} />
              <Text style={[styles.copyText, { color: colors.textInverse }]}>Copy Address</Text>
            </TouchableOpacity>

            {/* Warnings */}
            <View style={[styles.warningBox, { backgroundColor: colors.warningLight }]}>
              <Ionicons name="alert-circle" size={18} color={colors.warning} />
              <View style={{ flex: 1, marginLeft: 8 }}>
                <Text style={{ color: colors.warning, fontSize: 12, fontWeight: '600' }}>
                  Important
                </Text>
                <Text style={{ color: colors.textSecondary, fontSize: 12, marginTop: 2, lineHeight: 18 }}>
                  {`• Minimum deposit: ${currentNet?.minDeposit ?? '--'} ${currency}\n`}
                  {`• Required confirmations: ${currentNet?.confirmations ?? '--'}\n`}
                  {`• Only send ${currency} on the ${currentNet?.label ?? ''} network`}
                </Text>
              </View>
            </View>
          </>
        ) : null}
      </ScrollView>
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  backBtn: { flexDirection: 'row', alignItems: 'center', marginBottom: 24 },
  screenTitle: { fontSize: 18, fontWeight: '700', marginLeft: 12 },
  label: { fontSize: 13, fontWeight: '500', marginBottom: 8 },
  networkRow: { flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginBottom: 24 },
  networkChip: { paddingHorizontal: 14, paddingVertical: 8, borderRadius: 8, borderWidth: 1 },
  loadCenter: { alignItems: 'center', marginTop: 40 },
  addrBox: { padding: 16, borderRadius: 12, borderWidth: 1, marginBottom: 16 },
  addrText: { fontSize: 13, fontFamily: 'monospace', lineHeight: 20, textAlign: 'center' },
  copyBtn: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    paddingVertical: 14,
    borderRadius: 10,
    marginBottom: 24,
  },
  copyText: { fontWeight: '600', marginLeft: 8 },
  warningBox: { flexDirection: 'row', padding: 14, borderRadius: 10 },
});
