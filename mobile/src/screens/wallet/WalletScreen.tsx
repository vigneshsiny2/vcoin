// ═══════════════════════════════════════════════════════════════════════════
// Wallet Screen
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback, useMemo, useState } from 'react';
import {
  View,
  Text,
  FlatList,
  TouchableOpacity,
  TextInput,
  Switch,
  StyleSheet,
  RefreshControl,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Ionicons } from '@expo/vector-icons';
import { useNavigation } from '@react-navigation/native';
import type { NativeStackNavigationProp } from '@react-navigation/native-stack';
import type { WalletStackParamList } from '@navigation/types';
import { useTheme } from '@theme/index';
import { useAppSelector, useAppDispatch } from '@store/index';
import { toggleBalanceVisibility } from '@store/slices/uiSlice';
import { useBalance } from '@hooks/useBalance';
import CryptoIcon from '@components/common/CryptoIcon';
import SkeletonLoader from '@components/common/SkeletonLoader';
import type { Balance } from '../types/index';

type WalletNav = NativeStackNavigationProp<WalletStackParamList>;

export default function WalletScreen(): React.JSX.Element {
  const { colors, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const navigation = useNavigation<WalletNav>();
  const dispatch = useAppDispatch();
  const isBalanceHidden = useAppSelector((s) => s.ui.isBalanceHidden);
  const { spotBalances, totalUsdValue, isLoading } = useBalance();

  const [searchQuery, setSearchQuery] = useState('');
  const [hideZero, setHideZero] = useState(false);

  const filteredBalances = useMemo(() => {
    let result = spotBalances;
    if (hideZero) {
      result = result.filter((b) => parseFloat(b.total) > 0);
    }
    if (searchQuery.trim()) {
      const q = searchQuery.toUpperCase();
      result = result.filter((b) => b.currency.toUpperCase().includes(q));
    }
    return result;
  }, [spotBalances, hideZero, searchQuery]);

  const handleRefresh = useCallback(() => {
    // useBalance already fetches on mount, this triggers via RefreshControl
  }, []);

  const renderBalance = useCallback(
    ({ item }: { item: Balance }) => (
      <View style={[styles.balanceRow, { borderBottomColor: colors.border }]}>
        <CryptoIcon currency={item.currency} size={36} />
        <View style={[styles.balInfo, { marginLeft: spacing.md }]}>
          <Text style={[styles.currency, { color: colors.textPrimary }]}>
            {item.currency}
          </Text>
          <Text style={[styles.balAmount, { color: colors.textSecondary }]}>
            {isBalanceHidden ? '•••' : item.total}
          </Text>
        </View>
        <View style={styles.balRight}>
          <Text style={[styles.usdVal, { color: colors.textPrimary }]}>
            {isBalanceHidden ? '•••' : `$${item.usdValue}`}
          </Text>
          <View style={styles.balActions}>
            <TouchableOpacity
              onPress={() => navigation.navigate('Deposit', { currency: item.currency })}
              style={[styles.actionChip, { backgroundColor: colors.primaryLight }]}
            >
              <Text style={[styles.actionChipText, { color: colors.primary }]}>Deposit</Text>
            </TouchableOpacity>
            <TouchableOpacity
              onPress={() => navigation.navigate('Withdraw', { currency: item.currency })}
              style={[styles.actionChip, { backgroundColor: colors.surfaceVariant }]}
            >
              <Text style={[styles.actionChipText, { color: colors.textSecondary }]}>Withdraw</Text>
            </TouchableOpacity>
          </View>
        </View>
      </View>
    ),
    [isBalanceHidden, colors, spacing, navigation],
  );

  return (
    <View style={[styles.flex, { backgroundColor: colors.background }]}>
      <FlatList
        data={filteredBalances}
        renderItem={renderBalance}
        keyExtractor={(item) => item.currency}
        contentContainerStyle={{
          paddingTop: insets.top,
          paddingHorizontal: spacing.lg,
          paddingBottom: 100,
        }}
        refreshControl={
          <RefreshControl refreshing={isLoading} onRefresh={handleRefresh} tintColor={colors.primary} />
        }
        ListHeaderComponent={
          <View style={{ marginBottom: spacing.lg }}>
            {/* Total value */}
            <View style={styles.totalSection}>
              <Text style={[styles.totalLabel, { color: colors.textSecondary }]}>
                Total Balance
              </Text>
              <View style={styles.totalRow}>
                <Text style={[styles.totalValue, { color: colors.textPrimary }]}>
                  {isBalanceHidden ? '•••••••' : `$${totalUsdValue}`}
                </Text>
                <TouchableOpacity onPress={() => dispatch(toggleBalanceVisibility())}>
                  <Ionicons
                    name={isBalanceHidden ? 'eye-off' : 'eye'}
                    size={20}
                    color={colors.textMuted}
                  />
                </TouchableOpacity>
              </View>
            </View>

            {/* Search + hide zero */}
            <View style={[styles.searchRow, { backgroundColor: colors.surface, borderColor: colors.border }]}>
              <Ionicons name="search" size={16} color={colors.textMuted} />
              <TextInput
                style={[styles.searchInput, { color: colors.textPrimary }]}
                placeholder="Search assets"
                placeholderTextColor={colors.textMuted}
                value={searchQuery}
                onChangeText={setSearchQuery}
              />
            </View>
            <View style={styles.filterRow}>
              <Text style={{ color: colors.textSecondary, fontSize: 13 }}>
                Hide zero balances
              </Text>
              <Switch
                value={hideZero}
                onValueChange={setHideZero}
                trackColor={{ true: colors.primary, false: colors.surfaceVariant }}
                thumbColor="#FFFFFF"
              />
            </View>
          </View>
        }
      />
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  totalSection: { marginTop: 16, marginBottom: 24 },
  totalLabel: { fontSize: 13 },
  totalRow: { flexDirection: 'row', alignItems: 'center', gap: 12, marginTop: 4 },
  totalValue: { fontSize: 32, fontWeight: '800', fontVariant: ['tabular-nums'] },
  searchRow: {
    flexDirection: 'row',
    alignItems: 'center',
    borderWidth: 1,
    borderRadius: 8,
    paddingHorizontal: 12,
    height: 40,
    marginBottom: 12,
  },
  searchInput: { flex: 1, marginLeft: 8, fontSize: 14 },
  filterRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: 8,
  },
  balanceRow: {
    flexDirection: 'row',
    alignItems: 'center',
    paddingVertical: 14,
    borderBottomWidth: StyleSheet.hairlineWidth,
  },
  balInfo: { flex: 1 },
  currency: { fontSize: 15, fontWeight: '700' },
  balAmount: { fontSize: 12, marginTop: 2 },
  balRight: { alignItems: 'flex-end' },
  usdVal: { fontSize: 14, fontWeight: '600', marginBottom: 4 },
  balActions: { flexDirection: 'row', gap: 6 },
  actionChip: { paddingHorizontal: 10, paddingVertical: 4, borderRadius: 6 },
  actionChipText: { fontSize: 11, fontWeight: '600' },
});
