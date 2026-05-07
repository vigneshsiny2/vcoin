// ═══════════════════════════════════════════════════════════════════════════
// Home Screen
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback, useMemo } from 'react';
import {
  View,
  Text,
  FlatList,
  TouchableOpacity,
  RefreshControl,
  StyleSheet,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Ionicons } from '@expo/vector-icons';
import { useNavigation } from '@react-navigation/native';
import type { NativeStackNavigationProp } from '@react-navigation/native-stack';
import type { MarketsStackParamList } from '@navigation/types';
import { useTheme } from '@theme/index';
import { useAppSelector, useAppDispatch } from '@store/index';
import { toggleBalanceVisibility } from '@store/slices/uiSlice';
import { fetchBalancesThunk } from '@store/slices/balanceSlice';
import { fetchOpenOrdersThunk } from '@store/slices/orderSlice';
import { useBalance } from '@hooks/useBalance';
import { useTicker } from '@hooks/useTicker';
import { SUPPORTED_SYMBOLS } from '@constants/trading';
import CryptoIcon from '@components/common/CryptoIcon';
import PriceText from '@components/common/PriceText';
import SkeletonLoader from '@components/common/SkeletonLoader';
import type { Ticker } from '../types/index';

type NavProp = NativeStackNavigationProp<MarketsStackParamList>;

// ── Watchlist Row ───────────────────────────────────────────────────────

const WatchlistRow = React.memo(function WatchlistRow({
  symbol,
  onPress,
}: {
  symbol: string;
  onPress: (s: string) => void;
}) {
  const { colors, spacing } = useTheme();
  const { ticker, direction } = useTicker(symbol);

  const changeColor =
    ticker && parseFloat(ticker.priceChangePercent24h) >= 0
      ? colors.success
      : colors.danger;

  const handlePress = useCallback(() => onPress(symbol), [onPress, symbol]);

  if (!ticker) {
    return (
      <View style={[styles.row, { borderBottomColor: colors.border }]}>
        <SkeletonLoader width={36} height={36} borderRadius={18} />
        <View style={{ flex: 1, marginLeft: spacing.md }}>
          <SkeletonLoader width={80} height={14} />
        </View>
        <SkeletonLoader width={60} height={14} />
      </View>
    );
  }

  return (
    <TouchableOpacity
      style={[styles.row, { borderBottomColor: colors.border }]}
      onPress={handlePress}
      activeOpacity={0.6}
    >
      <CryptoIcon currency={symbol.replace('USDT', '')} size={36} />
      <View style={[styles.rowCenter, { marginLeft: spacing.md }]}>
        <Text style={[styles.symbolText, { color: colors.textPrimary }]}>
          {symbol.replace('USDT', '')}
        </Text>
        <Text style={[styles.pairText, { color: colors.textMuted }]}>
          / USDT
        </Text>
      </View>
      <View style={styles.rowRight}>
        <PriceText price={ticker.lastPrice} size="md" />
        <View
          style={[
            styles.changeBadge,
            { backgroundColor: changeColor + '20' },
          ]}
        >
          <Ionicons
            name={parseFloat(ticker.priceChangePercent24h) >= 0 ? 'caret-up' : 'caret-down'}
            size={10}
            color={changeColor}
          />
          <Text style={[styles.changeText, { color: changeColor }]}>
            {parseFloat(ticker.priceChangePercent24h).toFixed(2)}%
          </Text>
        </View>
      </View>
    </TouchableOpacity>
  );
});

// ── Main Screen ─────────────────────────────────────────────────────────

export default function HomeScreen(): React.JSX.Element {
  const { colors, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const dispatch = useAppDispatch();
  const navigation = useNavigation<NavProp>();

  const isBalanceHidden = useAppSelector((s) => s.ui.isBalanceHidden);
  const { totalUsdValue, isLoading: balLoading } = useBalance();
  const openOrders = useAppSelector((s) => s.orders.openOrders);
  const recentOrders = useMemo(() => openOrders.slice(0, 5), [openOrders]);

  const handleToggleBalance = useCallback(() => {
    dispatch(toggleBalanceVisibility());
  }, [dispatch]);

  const handleRefresh = useCallback(() => {
    dispatch(fetchBalancesThunk());
    dispatch(fetchOpenOrdersThunk({}));
  }, [dispatch]);

  const handleSymbolPress = useCallback(
    (symbol: string) => {
      navigation.navigate('Trading', { symbol });
    },
    [navigation],
  );

  const renderWatchlistItem = useCallback(
    ({ item }: { item: string }) => (
      <WatchlistRow symbol={item} onPress={handleSymbolPress} />
    ),
    [handleSymbolPress],
  );

  return (
    <View style={[styles.flex, { backgroundColor: colors.background }]}>
      <FlatList
        data={SUPPORTED_SYMBOLS}
        renderItem={renderWatchlistItem}
        keyExtractor={(item) => item}
        contentContainerStyle={{
          paddingTop: insets.top,
          paddingHorizontal: spacing.lg,
          paddingBottom: 100,
        }}
        refreshControl={
          <RefreshControl
            refreshing={balLoading}
            onRefresh={handleRefresh}
            tintColor={colors.primary}
          />
        }
        ListHeaderComponent={
          <View style={{ marginBottom: spacing.xl }}>
            {/* Portfolio header */}
            <View style={styles.portfolioRow}>
              <View>
                <Text style={[styles.portfolioLabel, { color: colors.textSecondary }]}>
                  Portfolio Value
                </Text>
                <View style={styles.valueRow}>
                  <Text style={[styles.portfolioValue, { color: colors.textPrimary }]}>
                    {isBalanceHidden ? '•••••••' : `$${totalUsdValue}`}
                  </Text>
                  <TouchableOpacity onPress={handleToggleBalance}>
                    <Ionicons
                      name={isBalanceHidden ? 'eye-off' : 'eye'}
                      size={20}
                      color={colors.textMuted}
                    />
                  </TouchableOpacity>
                </View>
              </View>
            </View>

            {/* Quick actions */}
            <View style={styles.actionsRow}>
              {(['arrow-down', 'arrow-up', 'trending-up', 'swap-horizontal'] as const).map(
                (icon, i) => {
                  const labels = ['Deposit', 'Withdraw', 'Trade', 'Convert'];
                  return (
                    <TouchableOpacity key={labels[i]} style={styles.actionItem} activeOpacity={0.7}>
                      <View
                        style={[styles.actionIcon, { backgroundColor: colors.primaryLight }]}
                      >
                        <Ionicons name={icon} size={20} color={colors.primary} />
                      </View>
                      <Text style={[styles.actionLabel, { color: colors.textSecondary }]}>
                        {labels[i]}
                      </Text>
                    </TouchableOpacity>
                  );
                },
              )}
            </View>

            {/* Section title */}
            <Text style={[styles.sectionTitle, { color: colors.textPrimary }]}>
              Watchlist
            </Text>
          </View>
        }
        ListFooterComponent={
          recentOrders.length > 0 ? (
            <View style={{ marginTop: spacing.xxl }}>
              <Text style={[styles.sectionTitle, { color: colors.textPrimary }]}>
                Recent Orders
              </Text>
              {recentOrders.map((order) => (
                <View
                  key={order.id}
                  style={[styles.orderRow, { borderBottomColor: colors.border }]}
                >
                  <View>
                    <Text style={[styles.orderSymbol, { color: colors.textPrimary }]}>
                      {order.symbol}
                    </Text>
                    <Text
                      style={{
                        color: order.side === 'buy' ? colors.success : colors.danger,
                        fontSize: 12,
                        fontWeight: '600',
                      }}
                    >
                      {order.side.toUpperCase()} · {order.quantity}
                    </Text>
                  </View>
                  <View
                    style={[
                      styles.statusBadge,
                      {
                        backgroundColor:
                          order.status === 'filled'
                            ? colors.successLight
                            : order.status === 'cancelled'
                              ? colors.dangerLight
                              : colors.surfaceVariant,
                      },
                    ]}
                  >
                    <Text
                      style={{
                        fontSize: 11,
                        fontWeight: '600',
                        color:
                          order.status === 'filled'
                            ? colors.success
                            : order.status === 'cancelled'
                              ? colors.danger
                              : colors.textSecondary,
                      }}
                    >
                      {order.status.toUpperCase()}
                    </Text>
                  </View>
                </View>
              ))}
            </View>
          ) : null
        }
      />
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  portfolioRow: { marginTop: 16, marginBottom: 24 },
  portfolioLabel: { fontSize: 13 },
  valueRow: { flexDirection: 'row', alignItems: 'center', marginTop: 4, gap: 12 },
  portfolioValue: { fontSize: 32, fontWeight: '800', fontVariant: ['tabular-nums'] },
  actionsRow: { flexDirection: 'row', justifyContent: 'space-between', marginBottom: 32 },
  actionItem: { alignItems: 'center' },
  actionIcon: { width: 48, height: 48, borderRadius: 24, justifyContent: 'center', alignItems: 'center', marginBottom: 6 },
  actionLabel: { fontSize: 11, fontWeight: '500' },
  sectionTitle: { fontSize: 18, fontWeight: '700', marginBottom: 12 },
  row: { flexDirection: 'row', alignItems: 'center', paddingVertical: 14, borderBottomWidth: StyleSheet.hairlineWidth },
  rowCenter: { flex: 1, flexDirection: 'row', alignItems: 'baseline' },
  symbolText: { fontSize: 16, fontWeight: '700' },
  pairText: { fontSize: 12, marginLeft: 2 },
  rowRight: { alignItems: 'flex-end' },
  changeBadge: { flexDirection: 'row', alignItems: 'center', paddingHorizontal: 6, paddingVertical: 2, borderRadius: 4, marginTop: 2 },
  changeText: { fontSize: 11, fontWeight: '600', marginLeft: 2 },
  orderRow: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', paddingVertical: 12, borderBottomWidth: StyleSheet.hairlineWidth },
  orderSymbol: { fontSize: 14, fontWeight: '600' },
  statusBadge: { paddingHorizontal: 8, paddingVertical: 4, borderRadius: 4 },
});
