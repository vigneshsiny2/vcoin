// ═══════════════════════════════════════════════════════════════════════════
// Trading Screen (Spot)
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback, useState } from 'react';
import { View, ScrollView, TouchableOpacity, Text, StyleSheet } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import type { NativeStackScreenProps } from '@react-navigation/native-stack';
import type { MarketsStackParamList } from '@navigation/types';
import { useTheme } from '@theme/index';
import type { OrderSide } from '../types/index';
import SymbolHeader from '@components/trading/SymbolHeader';
import TradingViewChart from '@components/trading/TradingViewChart';
import OrderBookComponent from '@components/trading/OrderBook';
import OrderForm from '@components/trading/OrderForm';
import OpenOrdersList from '@components/trading/OpenOrdersList';

type Props = NativeStackScreenProps<MarketsStackParamList, 'Trading'>;

type Tab = 'form' | 'orderbook';

export default function TradingScreen({ route, navigation }: Props): React.JSX.Element {
  const { symbol } = route.params;
  const { colors, spacing } = useTheme();
  const insets = useSafeAreaInsets();

  const [activeTab, setActiveTab] = useState<Tab>('form');
  const [side, setSide] = useState<OrderSide>('buy');
  const [prefillPrice, setPrefillPrice] = useState<string | undefined>();

  const handlePricePress = useCallback((price: string) => {
    setPrefillPrice(price);
    setActiveTab('form');
  }, []);

  return (
    <View style={[styles.flex, { backgroundColor: colors.background }]}>
      <ScrollView
        contentContainerStyle={{ paddingBottom: 100 }}
        stickyHeaderIndices={[0]}
      >
        {/* Header */}
        <View style={{ paddingTop: insets.top }}>
          <View style={[styles.navRow, { paddingHorizontal: spacing.lg }]}>
            <TouchableOpacity onPress={() => navigation.goBack()}>
              <Ionicons name="arrow-back" size={24} color={colors.textPrimary} />
            </TouchableOpacity>
          </View>
          <SymbolHeader symbol={symbol} />
        </View>

        {/* Chart */}
        <TradingViewChart symbol={symbol} />

        {/* Tab selector: Order Form | Order Book */}
        <View style={[styles.tabRow, { borderBottomColor: colors.border }]}>
          <TouchableOpacity
            style={[styles.tab, activeTab === 'form' && { borderBottomColor: colors.primary, borderBottomWidth: 2 }]}
            onPress={() => setActiveTab('form')}
          >
            <Text style={{ color: activeTab === 'form' ? colors.primary : colors.textMuted, fontWeight: '600', fontSize: 14 }}>
              Order
            </Text>
          </TouchableOpacity>
          <TouchableOpacity
            style={[styles.tab, activeTab === 'orderbook' && { borderBottomColor: colors.primary, borderBottomWidth: 2 }]}
            onPress={() => setActiveTab('orderbook')}
          >
            <Text style={{ color: activeTab === 'orderbook' ? colors.primary : colors.textMuted, fontWeight: '600', fontSize: 14 }}>
              Order Book
            </Text>
          </TouchableOpacity>
        </View>

        {/* Tab content */}
        {activeTab === 'form' ? (
          <View style={{ paddingHorizontal: spacing.lg, marginTop: spacing.md }}>
            <OrderForm
              symbol={symbol}
              side={side}
              onSideChange={setSide}
              prefillPrice={prefillPrice}
            />
          </View>
        ) : (
          <View style={{ paddingHorizontal: spacing.lg, marginTop: spacing.md }}>
            <OrderBookComponent symbol={symbol} onPricePress={handlePricePress} />
          </View>
        )}

        {/* Open orders */}
        <OpenOrdersList symbol={symbol} />
      </ScrollView>
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  navRow: { flexDirection: 'row', alignItems: 'center', paddingVertical: 8 },
  tabRow: { flexDirection: 'row', borderBottomWidth: StyleSheet.hairlineWidth, marginTop: 8 },
  tab: { flex: 1, alignItems: 'center', paddingVertical: 10 },
});
