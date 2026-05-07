// ═══════════════════════════════════════════════════════════════════════════
// TradingView Chart (WebView-based)
// ═══════════════════════════════════════════════════════════════════════════

import React, { useMemo, useState, useCallback } from 'react';
import { View, Text, TouchableOpacity, StyleSheet } from 'react-native';
import { WebView } from 'react-native-webview';
import { useTheme } from '@theme/index';
import { KLINE_INTERVALS } from '@constants/trading';
import type { KlineInterval } from '../types/index';

interface TradingViewChartProps {
  symbol: string;
  interval?: KlineInterval;
}

export default function TradingViewChart({
  symbol,
  interval: initialInterval = '1h',
}: TradingViewChartProps): React.JSX.Element {
  const { colors } = useTheme();
  const [interval, setInterval] = useState<KlineInterval>(initialInterval);

  const handleIntervalChange = useCallback((newInterval: KlineInterval) => {
    setInterval(newInterval);
  }, []);

  const chartHtml = useMemo(
    () => `
<!DOCTYPE html>
<html>
<head>
<meta name="viewport" content="width=device-width,initial-scale=1">
<style>
body { margin: 0; background: ${colors.background}; }
#chart { width: 100%; height: 100vh; }
</style>
<script src="https://unpkg.com/lightweight-charts@4.1.0/dist/lightweight-charts.standalone.production.js"></script>
</head>
<body>
<div id="chart"></div>
<script>
const chart = LightweightCharts.createChart('chart', {
  layout: {
    background: { type: 'solid', color: '${colors.background}' },
    textColor: '${colors.textSecondary}',
  },
  grid: {
    vertLines: { color: '${colors.border}' },
    horzLines: { color: '${colors.border}' },
  },
  crosshair: { mode: LightweightCharts.CrosshairMode.Normal },
  timeScale: { borderColor: '${colors.border}' },
  rightPriceScale: { borderColor: '${colors.border}' },
});
const series = chart.addCandlestickSeries({
  upColor: '${colors.success}',
  downColor: '${colors.danger}',
  wickUpColor: '${colors.success}',
  wickDownColor: '${colors.danger}',
  borderVisible: false,
});
// Generate sample candles for display
const now = Math.floor(Date.now() / 1000);
const data = [];
let price = 60000;
for (let i = 200; i >= 0; i--) {
  const time = now - i * 3600;
  const open = price + (Math.random() - 0.5) * 500;
  const close = open + (Math.random() - 0.5) * 800;
  const high = Math.max(open, close) + Math.random() * 300;
  const low = Math.min(open, close) - Math.random() * 300;
  price = close;
  data.push({ time, open, high, low, close });
}
series.setData(data);
chart.timeScale().fitContent();
</script>
</body>
</html>`,
    [colors, symbol, interval],
  );

  return (
    <View>
      {/* Interval selector */}
      <View style={[styles.intervalRow, { backgroundColor: colors.surface }]}>
        {KLINE_INTERVALS.map((iv) => (
          <TouchableOpacity
            key={iv}
            onPress={() => handleIntervalChange(iv)}
            style={[
              styles.intervalTab,
              iv === interval && { backgroundColor: colors.primaryLight },
            ]}
          >
            <Text
              style={[
                styles.intervalText,
                { color: iv === interval ? colors.primary : colors.textMuted },
              ]}
            >
              {iv}
            </Text>
          </TouchableOpacity>
        ))}
      </View>

      <View style={styles.chartContainer}>
        <WebView
          source={{ html: chartHtml }}
          style={{ backgroundColor: colors.background }}
          scrollEnabled={false}
          javaScriptEnabled
        />
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  intervalRow: { flexDirection: 'row', paddingHorizontal: 8, paddingVertical: 4 },
  intervalTab: { paddingHorizontal: 12, paddingVertical: 6, borderRadius: 6, marginRight: 4 },
  intervalText: { fontSize: 12, fontWeight: '600' },
  chartContainer: { height: 300 },
});
