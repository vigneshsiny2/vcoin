// ═══════════════════════════════════════════════════════════════════════════
// Toast Component — Global toast renderer
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback, useEffect, useRef } from 'react';
import { Text, StyleSheet, TouchableOpacity } from 'react-native';
import Animated, {
  useSharedValue,
  useAnimatedStyle,
  withTiming,
  runOnJS,
  SlideInUp,
  SlideOutUp,
} from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useAppSelector, useAppDispatch } from '@store/index';
import { hideToast } from '@store/slices/uiSlice';
import { useTheme } from '@theme/index';
import type { Toast as ToastType } from '../../types/index';

export default function ToastContainer(): React.JSX.Element | null {
  const toasts = useAppSelector((s) => s.ui.toasts);
  const insets = useSafeAreaInsets();

  if (toasts.length === 0) return null;

  return (
    <Animated.View
      style={[styles.container, { top: insets.top + 8 }]}
      pointerEvents="box-none"
    >
      {toasts.map((toast) => (
        <ToastItem key={toast.id} toast={toast} />
      ))}
    </Animated.View>
  );
}

function ToastItem({ toast }: { toast: ToastType }): React.JSX.Element {
  const dispatch = useAppDispatch();
  const { colors } = useTheme();
  const timerRef = useRef<ReturnType<typeof setTimeout>>();

  const bgColors: Record<ToastType['type'], string> = {
    success: colors.success,
    error: colors.danger,
    warning: colors.warning,
    info: colors.info,
  };

  const dismiss = useCallback(() => {
    dispatch(hideToast(toast.id));
  }, [dispatch, toast.id]);

  useEffect(() => {
    timerRef.current = setTimeout(dismiss, toast.duration);
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, [dismiss, toast.duration]);

  return (
    <Animated.View
      entering={SlideInUp.duration(250)}
      exiting={SlideOutUp.duration(200)}
    >
      <TouchableOpacity
        activeOpacity={0.9}
        onPress={dismiss}
        style={[
          styles.toast,
          { backgroundColor: bgColors[toast.type] },
        ]}
      >
        <Text style={styles.message}>{toast.message}</Text>
      </TouchableOpacity>
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  container: {
    position: 'absolute',
    left: 16,
    right: 16,
    zIndex: 9999,
  },
  toast: {
    paddingHorizontal: 16,
    paddingVertical: 14,
    borderRadius: 12,
    marginBottom: 8,
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 4 },
    shadowOpacity: 0.3,
    shadowRadius: 8,
    elevation: 6,
  },
  message: {
    color: '#FFFFFF',
    fontSize: 14,
    fontWeight: '600',
  },
});
