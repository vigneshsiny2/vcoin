// ═══════════════════════════════════════════════════════════════════════════
// PriceText — Animated price with color direction
// ═══════════════════════════════════════════════════════════════════════════

import React, { useEffect } from 'react';
import { StyleSheet } from 'react-native';
import Animated, {
  useSharedValue,
  useAnimatedStyle,
  withTiming,
  withSequence,
} from 'react-native-reanimated';
import { useTheme } from '@theme/index';

type Size = 'sm' | 'md' | 'lg';

interface PriceTextProps {
  price: string;
  previousPrice?: string;
  currency?: string;
  size?: Size;
  showSign?: boolean;
}

export default function PriceText({
  price,
  previousPrice,
  currency,
  size = 'md',
  showSign = false,
}: PriceTextProps): React.JSX.Element {
  const { colors } = useTheme();
  const flash = useSharedValue(1);

  const current = parseFloat(price);
  const previous = previousPrice ? parseFloat(previousPrice) : current;
  const isUp = current > previous;
  const isDown = current < previous;

  const color = isUp ? colors.success : isDown ? colors.danger : colors.textPrimary;

  useEffect(() => {
    if (previousPrice && price !== previousPrice) {
      flash.value = withSequence(
        withTiming(0.5, { duration: 80 }),
        withTiming(1, { duration: 300 }),
      );
    }
  }, [price, previousPrice, flash]);

  const animatedStyle = useAnimatedStyle(() => ({
    opacity: flash.value,
  }));

  const fontSizes: Record<Size, number> = { sm: 12, md: 16, lg: 24 };

  const sign = showSign ? (isUp ? '+' : isDown ? '' : '') : '';
  const display = `${sign}${price}${currency ? ` ${currency}` : ''}`;

  return (
    <Animated.Text
      style={[
        styles.text,
        animatedStyle,
        { color, fontSize: fontSizes[size] },
      ]}
    >
      {display}
    </Animated.Text>
  );
}

const styles = StyleSheet.create({
  text: { fontWeight: '600', fontVariant: ['tabular-nums'] },
});
