// ═══════════════════════════════════════════════════════════════════════════
// Root Navigator
// ═══════════════════════════════════════════════════════════════════════════

import React from 'react';
import { ActivityIndicator, StyleSheet, View } from 'react-native';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import { useAppSelector } from '@store/index';
import { useTheme } from '@theme/index';
import AuthStack from './AuthStack';
import MainTabs from './MainTabs';

type RootParamList = {
  Auth: undefined;
  MainTabs: undefined;
};

const Stack = createNativeStackNavigator<RootParamList>();

export default function RootNavigator(): React.JSX.Element {
  const isAuthenticated = useAppSelector((s) => s.auth.isAuthenticated);
  const isBootstrapping = useAppSelector((s) => s.auth.isBootstrapping);
  const { colors } = useTheme();

  // While checking stored auth, show an explicit loading UI (never a blank frame)
  if (isBootstrapping) {
    return (
      <View style={[styles.bootContainer, { backgroundColor: colors.background }]}>
        <ActivityIndicator size="large" color={colors.primary} />
      </View>
    );
  }

  return (
    <Stack.Navigator screenOptions={{ headerShown: false, animation: 'fade' }}>
      {isAuthenticated ? (
        <Stack.Screen name="MainTabs" component={MainTabs} />
      ) : (
        <Stack.Screen name="Auth" component={AuthStack} />
      )}
    </Stack.Navigator>
  );
}

const styles = StyleSheet.create({
  bootContainer: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
  },
});
