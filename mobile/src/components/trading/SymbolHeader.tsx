// ═══════════════════════════════════════════════════════════════════════════
// SymbolHeader Component
// ═══════════════════════════════════════════════════════════════════════════

import React from 'react';
import { View, Text, StyleSheet } from 'react-native';
import { useTheme } from '@theme/index';
import { useTicker } from '@hooks/useTicker';
import PriceText from '@components/common/PriceText';

interface SymbolHeaderProps {
  symbol: string;
}

export default React.memo(function SymbolHeader({ symbol }: SymbolHeaderProps): React.JSX.Element {
  const { colors, spacing } = useTheme();
  const { ticker } = useTicker(symbol);

  const changeColor = ticker
    ? parseFloat(ticker.priceChangePercent24h) >= 0
      ? colors.success
      : colors.danger
    : colors.textSecondary;

  return (
    <View style={[styles.container, { backgroundColor: colors.surface, paddingHorizontal: spacing.lg }]}>
      <View style={styles.mainRow}>
        <Text style={[styles.symbolText, { color: colors.textPrimary }]}>
          {symbol.replace('USDT', '')}/USDT
        </Text>
        {ticker ? (
          <PriceText price={ticker.lastPrice} size="lg" />
        ) : (
          <Text style={[styles.price, { color: colors.textPrimary }]}>--</Text>
        )}
      </View>

      {ticker ? (
        <View style={styles.statsRow}>
          <Text style={[styles.changeText, { color: changeColor }]}>
            {parseFloat(ticker.priceChangePercent24h) >= 0 ? '+' : ''}
            {parseFloat(ticker.priceChangePercent24h).toFixed(2)}%
          </Text>
          <Text style={[styles.stat, { color: colors.textMuted }]}>
            H {parseFloat(ticker.high24h).toFixed(2)}
          </Text>
          <Text style={[styles.stat, { color: colors.textMuted }]}>
            L {parseFloat(ticker.low24h).toFixed(2)}
          </Text>
          <Text style={[styles.stat, { color: colors.textMuted }]}>
            Vol {parseFloat(ticker.volume24h).toFixed(0)}
          </Text>
        </View>
      ) : null}
    </View>
  );
});

const styles = StyleSheet.create({
  container: { paddingVertical: 12 },
  mainRow: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
  symbolText: { fontSize: 18, fontWeight: '700' },
  price: { fontSize: 24, fontWeight: '800' },
  statsRow: { flexDirection: 'row', gap: 16, marginTop: 4 },
  changeText: { fontSize: 13, fontWeight: '600' },
  stat: { fontSize: 12 },
});
