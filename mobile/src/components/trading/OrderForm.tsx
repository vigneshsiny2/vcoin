// ═══════════════════════════════════════════════════════════════════════════
// Order Form Component
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { View, Text, TouchableOpacity, StyleSheet, Alert } from 'react-native';
import Decimal from 'decimal.js';
import { useTheme } from '@theme/index';
import { useOrders } from '@hooks/useOrders';
import { useBalance } from '@hooks/useBalance';
import { useTicker } from '@hooks/useTicker';
import { SYMBOL_CONFIG, ORDER_PERCENTAGE_OPTIONS } from '@constants/trading';
import type { OrderSide, OrderType, MarketType } from '../types/index';
import Input from '@components/common/Input';
import Button from '@components/common/Button';
import BottomSheet from '@components/common/BottomSheet';

interface OrderFormProps {
  symbol: string;
  side: OrderSide;
  onSideChange: (side: OrderSide) => void;
  prefillPrice?: string;
}

const ORDER_TYPES: { label: string; value: OrderType }[] = [
  { label: 'Limit', value: 'limit' },
  { label: 'Market', value: 'market' },
  { label: 'Stop', value: 'stop_limit' },
];

export default function OrderForm({
  symbol,
  side,
  onSideChange,
  prefillPrice,
}: OrderFormProps): React.JSX.Element {
  const { colors, spacing } = useTheme();
  const { placeOrder, isPlacingOrder } = useOrders(symbol);
  const { getBalance } = useBalance();
  const { ticker } = useTicker(symbol);
  const config = SYMBOL_CONFIG[symbol];

  const [orderType, setOrderType] = useState<OrderType>('limit');
  const [price, setPrice] = useState('');
  const [quantity, setQuantity] = useState('');
  const [showConfirm, setShowConfirm] = useState(false);

  useEffect(() => {
    if (prefillPrice) setPrice(prefillPrice);
  }, [prefillPrice]);

  const quoteBalance = useMemo(() => {
    const bal = getBalance(config?.quoteAsset ?? 'USDT');
    return bal?.available ?? '0';
  }, [getBalance, config]);

  const baseBalance = useMemo(() => {
    const bal = getBalance(config?.baseAsset ?? 'BTC');
    return bal?.available ?? '0';
  }, [getBalance, config]);

  const effectivePrice = orderType === 'market'
    ? (ticker?.lastPrice ?? '0')
    : price;

  const total = useMemo(() => {
    if (!quantity || !effectivePrice) return '0.00';
    try {
      return new Decimal(quantity).mul(new Decimal(effectivePrice)).toFixed(2);
    } catch {
      return '0.00';
    }
  }, [quantity, effectivePrice]);

  const fee = useMemo(() => {
    try {
      return new Decimal(total).mul('0.001').toFixed(4);
    } catch {
      return '0.0000';
    }
  }, [total]);

  const handlePercentage = useCallback(
    (pct: string) => {
      const p = new Decimal(pct);
      if (side === 'buy') {
        const ep = new Decimal(effectivePrice || '1');
        const maxQty = new Decimal(quoteBalance).div(ep).mul(p);
        setQuantity(maxQty.toFixed(config?.quantityPrecision ?? 4));
      } else {
        const maxQty = new Decimal(baseBalance).mul(p);
        setQuantity(maxQty.toFixed(config?.quantityPrecision ?? 4));
      }
    },
    [side, effectivePrice, quoteBalance, baseBalance, config],
  );

  const handleSubmit = useCallback(() => {
    if (orderType !== 'market' && !price) return;
    if (!quantity) return;
    setShowConfirm(true);
  }, [orderType, price, quantity]);

  const handleConfirm = useCallback(async () => {
    setShowConfirm(false);
    try {
      await placeOrder({
        symbol,
        marketType: 'spot' as MarketType,
        orderType,
        side,
        quantity,
        price: orderType !== 'market' ? price : undefined,
      });
    } catch {
      // Error handled by Redux
    }
  }, [placeOrder, symbol, orderType, side, quantity, price]);

  return (
    <View style={[styles.container, { backgroundColor: colors.surface, padding: spacing.lg }]}>
      {/* Buy / Sell toggle */}
      <View style={[styles.sideRow, { backgroundColor: colors.surfaceVariant, borderRadius: 8 }]}>
        <TouchableOpacity
          style={[
            styles.sideTab,
            side === 'buy' && { backgroundColor: colors.success },
          ]}
          onPress={() => onSideChange('buy')}
        >
          <Text style={[styles.sideText, { color: side === 'buy' ? '#FFF' : colors.textMuted }]}>
            Buy
          </Text>
        </TouchableOpacity>
        <TouchableOpacity
          style={[
            styles.sideTab,
            side === 'sell' && { backgroundColor: colors.danger },
          ]}
          onPress={() => onSideChange('sell')}
        >
          <Text style={[styles.sideText, { color: side === 'sell' ? '#FFF' : colors.textMuted }]}>
            Sell
          </Text>
        </TouchableOpacity>
      </View>

      {/* Order type tabs */}
      <View style={styles.typeRow}>
        {ORDER_TYPES.map((t) => (
          <TouchableOpacity
            key={t.value}
            onPress={() => setOrderType(t.value)}
            style={[
              styles.typeTab,
              orderType === t.value && { borderBottomColor: colors.primary, borderBottomWidth: 2 },
            ]}
          >
            <Text
              style={{
                color: orderType === t.value ? colors.primary : colors.textMuted,
                fontSize: 13,
                fontWeight: '600',
              }}
            >
              {t.label}
            </Text>
          </TouchableOpacity>
        ))}
      </View>

      {/* Price input (hidden for market) */}
      {orderType !== 'market' ? (
        <Input
          label="Price"
          placeholder="0.00"
          value={price}
          onChangeText={setPrice}
          keyboardType="decimal-pad"
        />
      ) : null}

      {/* Quantity input */}
      <Input
        label={`Amount (${config?.baseAsset ?? ''})`}
        placeholder="0.00"
        value={quantity}
        onChangeText={setQuantity}
        keyboardType="decimal-pad"
      />

      {/* Percentage buttons */}
      <View style={styles.pctRow}>
        {ORDER_PERCENTAGE_OPTIONS.map((opt) => (
          <TouchableOpacity
            key={opt.value}
            style={[styles.pctBtn, { backgroundColor: colors.surfaceVariant }]}
            onPress={() => handlePercentage(opt.value)}
          >
            <Text style={[styles.pctText, { color: colors.textSecondary }]}>{opt.label}</Text>
          </TouchableOpacity>
        ))}
      </View>

      {/* Available */}
      <View style={styles.infoRow}>
        <Text style={{ color: colors.textMuted, fontSize: 12 }}>Available</Text>
        <Text style={{ color: colors.textSecondary, fontSize: 12, fontVariant: ['tabular-nums'] }}>
          {side === 'buy' ? `${quoteBalance} USDT` : `${baseBalance} ${config?.baseAsset ?? ''}`}
        </Text>
      </View>

      {/* Total + Fee */}
      <View style={styles.infoRow}>
        <Text style={{ color: colors.textMuted, fontSize: 12 }}>Total</Text>
        <Text style={{ color: colors.textPrimary, fontSize: 13, fontWeight: '600' }}>
          ≈ ${total}
        </Text>
      </View>
      <View style={styles.infoRow}>
        <Text style={{ color: colors.textMuted, fontSize: 12 }}>Est. Fee (0.1%)</Text>
        <Text style={{ color: colors.textMuted, fontSize: 12 }}>${fee}</Text>
      </View>

      {/* Submit */}
      <Button
        title={`${side === 'buy' ? 'Buy' : 'Sell'} ${config?.baseAsset ?? symbol}`}
        onPress={handleSubmit}
        isLoading={isPlacingOrder}
        variant={side === 'buy' ? 'success' : 'danger'}
        fullWidth
        size="lg"
      />

      {/* Confirm sheet */}
      <BottomSheet
        isVisible={showConfirm}
        onClose={() => setShowConfirm(false)}
        title="Confirm Order"
        snapPoints={[0.4]}
      >
        <View style={{ gap: 12, paddingBottom: 24 }}>
          <View style={styles.confirmRow}>
            <Text style={{ color: colors.textMuted }}>Symbol</Text>
            <Text style={{ color: colors.textPrimary, fontWeight: '600' }}>{symbol}</Text>
          </View>
          <View style={styles.confirmRow}>
            <Text style={{ color: colors.textMuted }}>Side</Text>
            <Text style={{ color: side === 'buy' ? colors.success : colors.danger, fontWeight: '600' }}>
              {side.toUpperCase()}
            </Text>
          </View>
          <View style={styles.confirmRow}>
            <Text style={{ color: colors.textMuted }}>Type</Text>
            <Text style={{ color: colors.textPrimary }}>{orderType}</Text>
          </View>
          {orderType !== 'market' ? (
            <View style={styles.confirmRow}>
              <Text style={{ color: colors.textMuted }}>Price</Text>
              <Text style={{ color: colors.textPrimary }}>{price}</Text>
            </View>
          ) : null}
          <View style={styles.confirmRow}>
            <Text style={{ color: colors.textMuted }}>Quantity</Text>
            <Text style={{ color: colors.textPrimary }}>{quantity}</Text>
          </View>
          <View style={styles.confirmRow}>
            <Text style={{ color: colors.textMuted }}>Total</Text>
            <Text style={{ color: colors.textPrimary, fontWeight: '700' }}>${total}</Text>
          </View>
          <Button
            title="Confirm"
            onPress={handleConfirm}
            variant={side === 'buy' ? 'success' : 'danger'}
            fullWidth
            size="lg"
          />
        </View>
      </BottomSheet>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { borderRadius: 12 },
  sideRow: { flexDirection: 'row', marginBottom: 12, overflow: 'hidden' },
  sideTab: { flex: 1, paddingVertical: 10, alignItems: 'center', borderRadius: 8 },
  sideText: { fontWeight: '700', fontSize: 14 },
  typeRow: { flexDirection: 'row', marginBottom: 16, gap: 16 },
  typeTab: { paddingBottom: 6 },
  pctRow: { flexDirection: 'row', gap: 8, marginBottom: 12 },
  pctBtn: { flex: 1, paddingVertical: 6, borderRadius: 6, alignItems: 'center' },
  pctText: { fontSize: 12, fontWeight: '600' },
  infoRow: { flexDirection: 'row', justifyContent: 'space-between', marginBottom: 8 },
  confirmRow: { flexDirection: 'row', justifyContent: 'space-between' },
});
