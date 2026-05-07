// ═══════════════════════════════════════════════════════════════════════════
// OrderBook Component — Bids/Asks with depth bars
// ═══════════════════════════════════════════════════════════════════════════

import React, { useMemo, useCallback } from 'react';
import { View, Text, TouchableOpacity, StyleSheet, FlatList } from 'react-native';
import { useTheme } from '@theme/index';
import { useOrderBook } from '@hooks/useOrderBook';
import type { PriceLevel } from '../types/index';

interface OrderBookProps {
  symbol: string;
  onPricePress?: (price: string) => void;
}

export default React.memo(function OrderBookComponent({
  symbol,
  onPricePress,
}: OrderBookProps): React.JSX.Element {
  const { colors, spacing } = useTheme();
  const { orderBook } = useOrderBook(symbol);

  const asks = useMemo(() => {
    if (!orderBook) return [];
    return orderBook.asks.slice(0, 10).reverse();
  }, [orderBook]);

  const bids = useMemo(() => {
    if (!orderBook) return [];
    return orderBook.bids.slice(0, 10);
  }, [orderBook]);

  const maxQty = useMemo(() => {
    const all = [...asks, ...bids];
    if (all.length === 0) return 1;
    return Math.max(...all.map((l) => parseFloat(l.quantity)));
  }, [asks, bids]);

  const midPrice = useMemo(() => {
    if (asks.length > 0 && bids.length > 0) {
      const bestAsk = parseFloat(asks[asks.length - 1].price);
      const bestBid = parseFloat(bids[0].price);
      return ((bestAsk + bestBid) / 2).toFixed(2);
    }
    return '--';
  }, [asks, bids]);

  const handlePress = useCallback(
    (price: string) => {
      onPricePress?.(price);
    },
    [onPricePress],
  );

  const renderLevel = useCallback(
    (level: PriceLevel, side: 'ask' | 'bid') => {
      const depthPercent = (parseFloat(level.quantity) / maxQty) * 100;
      const barColor = side === 'ask' ? colors.dangerLight : colors.successLight;
      const priceColor = side === 'ask' ? colors.danger : colors.success;

      return (
        <TouchableOpacity
          onPress={() => handlePress(level.price)}
          style={styles.levelRow}
          activeOpacity={0.7}
        >
          <View
            style={[
              styles.depthBar,
              {
                backgroundColor: barColor,
                width: `${depthPercent}%`,
                [side === 'ask' ? 'right' : 'left']: 0,
              },
            ]}
          />
          <Text style={[styles.price, { color: priceColor }]}>
            {parseFloat(level.price).toFixed(2)}
          </Text>
          <Text style={[styles.qty, { color: colors.textSecondary }]}>
            {parseFloat(level.quantity).toFixed(4)}
          </Text>
        </TouchableOpacity>
      );
    },
    [maxQty, colors, handlePress],
  );

  return (
    <View style={[styles.container, { backgroundColor: colors.surface }]}>
      {/* Header */}
      <View style={[styles.header, { borderBottomColor: colors.border }]}>
        <Text style={[styles.headerText, { color: colors.textMuted }]}>Price (USDT)</Text>
        <Text style={[styles.headerText, { color: colors.textMuted }]}>Qty</Text>
      </View>

      {/* Asks (sells) */}
      {asks.map((level, i) => (
        <View key={`ask-${i}`}>{renderLevel(level, 'ask')}</View>
      ))}

      {/* Mid price */}
      <View style={[styles.midRow, { backgroundColor: colors.surfaceVariant }]}>
        <Text style={[styles.midPrice, { color: colors.primary }]}>{midPrice}</Text>
      </View>

      {/* Bids (buys) */}
      {bids.map((level, i) => (
        <View key={`bid-${i}`}>{renderLevel(level, 'bid')}</View>
      ))}
    </View>
  );
});

const styles = StyleSheet.create({
  container: { borderRadius: 8, overflow: 'hidden' },
  header: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    paddingHorizontal: 12,
    paddingVertical: 6,
    borderBottomWidth: StyleSheet.hairlineWidth,
  },
  headerText: { fontSize: 11, fontWeight: '500' },
  levelRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    paddingHorizontal: 12,
    paddingVertical: 4,
    position: 'relative',
  },
  depthBar: { position: 'absolute', top: 0, bottom: 0 },
  price: { fontSize: 12, fontWeight: '600', fontVariant: ['tabular-nums'], zIndex: 1 },
  qty: { fontSize: 12, fontVariant: ['tabular-nums'], zIndex: 1 },
  midRow: { paddingVertical: 6, alignItems: 'center' },
  midPrice: { fontSize: 14, fontWeight: '700' },
});
