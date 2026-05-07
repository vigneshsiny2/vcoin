// ═══════════════════════════════════════════════════════════════════════════
// Button Component
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback } from 'react';
import {
  TouchableOpacity,
  Text,
  ActivityIndicator,
  StyleSheet,
  ViewStyle,
} from 'react-native';
import { useTheme } from '@theme/index';

type Variant = 'primary' | 'secondary' | 'success' | 'danger' | 'ghost';
type Size = 'sm' | 'md' | 'lg';

interface ButtonProps {
  title: string;
  onPress: () => void;
  variant?: Variant;
  size?: Size;
  isLoading?: boolean;
  isDisabled?: boolean;
  leftIcon?: React.ReactNode;
  fullWidth?: boolean;
}

export default function Button({
  title,
  onPress,
  variant = 'primary',
  size = 'md',
  isLoading = false,
  isDisabled = false,
  leftIcon,
  fullWidth = false,
}: ButtonProps): React.JSX.Element {
  const { colors, spacing } = useTheme();
  const disabled = isDisabled || isLoading;

  const handlePress = useCallback(() => {
    if (!disabled) onPress();
  }, [disabled, onPress]);

  const bgColors: Record<Variant, string> = {
    primary: colors.primary,
    secondary: colors.surface,
    success: colors.success,
    danger: colors.danger,
    ghost: 'transparent',
  };

  const textColors: Record<Variant, string> = {
    primary: colors.textInverse,
    secondary: colors.textPrimary,
    success: '#FFFFFF',
    danger: '#FFFFFF',
    ghost: colors.primary,
  };

  const heights: Record<Size, number> = { sm: 36, md: 48, lg: 56 };
  const fontSizes: Record<Size, number> = { sm: 13, md: 15, lg: 17 };

  const containerStyle: ViewStyle = {
    backgroundColor: disabled ? colors.surfaceVariant : bgColors[variant],
    height: heights[size],
    borderRadius: spacing.sm,
    paddingHorizontal: spacing.lg,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    ...(fullWidth ? { width: '100%' } : {}),
    ...(variant === 'secondary'
      ? { borderWidth: 1, borderColor: colors.border }
      : {}),
    opacity: disabled ? 0.6 : 1,
  };

  return (
    <TouchableOpacity
      onPress={handlePress}
      activeOpacity={0.7}
      disabled={disabled}
      style={containerStyle}
    >
      {isLoading ? (
        <ActivityIndicator
          color={textColors[variant]}
          size="small"
        />
      ) : (
        <>
          {leftIcon}
          <Text
            style={[
              styles.text,
              {
                color: disabled ? colors.textDisabled : textColors[variant],
                fontSize: fontSizes[size],
                marginLeft: leftIcon ? 8 : 0,
              },
            ]}
          >
            {title}
          </Text>
        </>
      )}
    </TouchableOpacity>
  );
}

const styles = StyleSheet.create({
  text: { fontWeight: '600' },
});
