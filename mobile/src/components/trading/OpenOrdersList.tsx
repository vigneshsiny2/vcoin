// ═══════════════════════════════════════════════════════════════════════════
// Open Orders List Component
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback } from 'react';
import { View, Text, FlatList, TouchableOpacity, StyleSheet, ActivityIndicator } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { useTheme } from '@theme/index';
import { useOrders } from '@hooks/useOrders';
import type { Order } from '../types/index';
import EmptyState from '@components/common/EmptyState';

interface OpenOrdersListProps {
  symbol: string;
}

export default function OpenOrdersList({ symbol }: OpenOrdersListProps): React.JSX.Element {
  const { colors, spacing } = useTheme();
  const { openOrders, isLoading, cancelOrder, cancellingOrderId } = useOrders(symbol);

  const renderItem = useCallback(
    ({ item }: { item: Order }) => {
      const isCancelling = cancellingOrderId === item.id;
      const filledPct = item.quantity !== '0'
        ? ((parseFloat(item.filledQuantity) / parseFloat(item.quantity)) * 100).toFixed(0)
        : '0';

      return (
        <View style={[styles.orderRow, { borderBottomColor: colors.border }]}>
          <View style={styles.orderLeft}>
            <View style={styles.orderTop}>
              <Text
                style={{
                  color: item.side === 'buy' ? colors.success : colors.danger,
                  fontSize: 12,
                  fontWeight: '700',
                }}
              >
                {item.side.toUpperCase()}
              </Text>
              <Text style={[styles.orderType, { color: colors.textMuted }]}>
                {item.orderType}
              </Text>
            </View>
            <Text style={[styles.orderPrice, { color: colors.textPrimary }]}>
              {item.price ?? 'Market'} × {item.quantity}
            </Text>
            <Text style={{ color: colors.textMuted, fontSize: 11 }}>
              Filled: {filledPct}%
            </Text>
          </View>

          <TouchableOpacity
            onPress={() => cancelOrder(item.id)}
            disabled={isCancelling}
            style={[styles.cancelBtn, { borderColor: colors.danger }]}
          >
            {isCancelling ? (
              <ActivityIndicator size="small" color={colors.danger} />
            ) : (
              <Ionicons name="close" size={16} color={colors.danger} />
            )}
          </TouchableOpacity>
        </View>
      );
    },
    [cancelOrder, cancellingOrderId, colors],
  );

  if (!isLoading && openOrders.length === 0) {
    return (
      <EmptyState
        icon="receipt-outline"
        title="No Open Orders"
        subtitle="Your active orders will appear here"
      />
    );
  }

  return (
    <View>
      <Text style={[styles.sectionTitle, { color: colors.textPrimary, paddingHorizontal: spacing.lg }]}>
        Open Orders ({openOrders.length})
      </Text>
      <FlatList
        data={openOrders}
        renderItem={renderItem}
        keyExtractor={(item) => item.id}
        scrollEnabled={false}
        contentContainerStyle={{ paddingHorizontal: spacing.lg }}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  sectionTitle: { fontSize: 15, fontWeight: '700', marginBottom: 8, marginTop: 16 },
  orderRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingVertical: 12,
    borderBottomWidth: StyleSheet.hairlineWidth,
  },
  orderLeft: { flex: 1 },
  orderTop: { flexDirection: 'row', gap: 8, marginBottom: 2 },
  orderType: { fontSize: 12 },
  orderPrice: { fontSize: 13, fontWeight: '600', fontVariant: ['tabular-nums'] },
  cancelBtn: {
    width: 32,
    height: 32,
    borderRadius: 16,
    borderWidth: 1,
    justifyContent: 'center',
    alignItems: 'center',
    marginLeft: 12,
  },
});
