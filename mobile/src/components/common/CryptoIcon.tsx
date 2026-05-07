// ═══════════════════════════════════════════════════════════════════════════
// CryptoIcon Component
// ═══════════════════════════════════════════════════════════════════════════

import React, { useMemo } from 'react';
import { View, Text, StyleSheet } from 'react-native';

interface CryptoIconProps {
  currency: string;
  size?: number;
}

const CURRENCY_COLORS: Record<string, string> = {
  BTC: '#F7931A',
  ETH: '#627EEA',
  BNB: '#F3BA2F',
  USDT: '#26A17B',
  SOL: '#9945FF',
  ADA: '#0033AD',
  XRP: '#23292F',
  DOGE: '#C2A633',
  DOT: '#E6007A',
  AVAX: '#E84142',
};

export default function CryptoIcon({
  currency,
  size = 36,
}: CryptoIconProps): React.JSX.Element {
  const bgColor = useMemo(
    () => CURRENCY_COLORS[currency.toUpperCase()] ?? '#5E6673',
    [currency],
  );

  const letter = currency.charAt(0).toUpperCase();
  const fontSize = size * 0.4;

  return (
    <View
      style={[
        styles.container,
        { width: size, height: size, borderRadius: size / 2, backgroundColor: bgColor },
      ]}
    >
      <Text style={[styles.letter, { fontSize }]}>{letter}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { justifyContent: 'center', alignItems: 'center' },
  letter: { color: '#FFFFFF', fontWeight: '700' },
});
