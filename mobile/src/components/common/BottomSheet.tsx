// ═══════════════════════════════════════════════════════════════════════════
// BottomSheet Component
// ═══════════════════════════════════════════════════════════════════════════

import React, { useCallback } from 'react';
import {
  View,
  Text,
  Modal,
  TouchableWithoutFeedback,
  StyleSheet,
  Dimensions,
  ScrollView,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useTheme } from '@theme/index';

interface BottomSheetProps {
  isVisible: boolean;
  onClose: () => void;
  title?: string;
  children: React.ReactNode;
  snapPoints?: number[];
}

const { height: SCREEN_HEIGHT } = Dimensions.get('window');

export default function BottomSheet({
  isVisible,
  onClose,
  title,
  children,
  snapPoints = [0.5],
}: BottomSheetProps): React.JSX.Element {
  const { colors, spacing } = useTheme();
  const insets = useSafeAreaInsets();

  const maxHeight = SCREEN_HEIGHT * (snapPoints[snapPoints.length - 1] ?? 0.5);

  const handleBackdropPress = useCallback(() => {
    onClose();
  }, [onClose]);

  return (
    <Modal
      visible={isVisible}
      transparent
      animationType="slide"
      statusBarTranslucent
      onRequestClose={onClose}
    >
      <TouchableWithoutFeedback onPress={handleBackdropPress}>
        <View style={[styles.backdrop, { backgroundColor: colors.overlay }]} />
      </TouchableWithoutFeedback>

      <View
        style={[
          styles.sheet,
          {
            maxHeight,
            backgroundColor: colors.surface,
            paddingBottom: insets.bottom + spacing.lg,
          },
        ]}
      >
        {/* Drag handle */}
        <View style={styles.handleRow}>
          <View style={[styles.handle, { backgroundColor: colors.textMuted }]} />
        </View>

        {title ? (
          <Text
            style={[
              styles.title,
              { color: colors.textPrimary, marginHorizontal: spacing.lg },
            ]}
          >
            {title}
          </Text>
        ) : null}

        <ScrollView
          style={{ paddingHorizontal: spacing.lg }}
          showsVerticalScrollIndicator={false}
        >
          {children}
        </ScrollView>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1 },
  sheet: {
    position: 'absolute',
    bottom: 0,
    left: 0,
    right: 0,
    borderTopLeftRadius: 20,
    borderTopRightRadius: 20,
  },
  handleRow: { alignItems: 'center', paddingVertical: 12 },
  handle: { width: 40, height: 4, borderRadius: 2 },
  title: { fontSize: 18, fontWeight: '700', marginBottom: 16 },
});
