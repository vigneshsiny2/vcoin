// ═══════════════════════════════════════════════════════════════════════════
// Main Tab Navigator
// ═══════════════════════════════════════════════════════════════════════════

import React, { useMemo } from 'react';
import { StyleSheet, Platform } from 'react-native';
import { createBottomTabNavigator } from '@react-navigation/bottom-tabs';
import { Ionicons } from '@expo/vector-icons';
import type { MainTabParamList } from './types';
import { useTheme } from '@theme/index';
import { useAppSelector } from '@store/index';
import HomeStack from './stacks/HomeStack';
import MarketsStack from './stacks/MarketsStack';
import FuturesStack from './stacks/FuturesStack';
import WalletStack from './stacks/WalletStack';
import ProfileStack from './stacks/ProfileStack';

const Tab = createBottomTabNavigator<MainTabParamList>();

type IoniconsName = React.ComponentProps<typeof Ionicons>['name'];

const TAB_ICONS: Record<string, { focused: IoniconsName; unfocused: IoniconsName }> = {
  Home: { focused: 'home', unfocused: 'home-outline' },
  Markets: { focused: 'trending-up', unfocused: 'trending-up-outline' },
  Futures: { focused: 'bar-chart', unfocused: 'bar-chart-outline' },
  Wallet: { focused: 'wallet', unfocused: 'wallet-outline' },
  Profile: { focused: 'person', unfocused: 'person-outline' },
};

export default function MainTabs(): React.JSX.Element {
  const { colors } = useTheme();
  const unreadCount = useAppSelector((s) => s.notifications.unreadCount);

  const tabBarStyle = useMemo(
    () => ({
      backgroundColor: colors.tabBarBackground,
      borderTopColor: colors.tabBarBorder,
      borderTopWidth: StyleSheet.hairlineWidth,
      paddingBottom: Platform.OS === 'ios' ? 20 : 8,
      paddingTop: 8,
      height: Platform.OS === 'ios' ? 85 : 65,
    }),
    [colors],
  );

  return (
    <Tab.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.tabBarActive,
        tabBarInactiveTintColor: colors.tabBarInactive,
        tabBarStyle,
        tabBarLabelStyle: styles.tabLabel,
        tabBarIcon: ({ focused, color, size }) => {
          const icons = TAB_ICONS[route.name];
          const iconName = focused ? icons.focused : icons.unfocused;
          return <Ionicons name={iconName} size={size} color={color} />;
        },
        tabBarBadge: route.name === 'Profile' && unreadCount > 0 ? unreadCount : undefined,
        tabBarBadgeStyle: styles.badge,
      })}
    >
      <Tab.Screen name="Home" component={HomeStack} />
      <Tab.Screen name="Markets" component={MarketsStack} />
      <Tab.Screen name="Futures" component={FuturesStack} />
      <Tab.Screen name="Wallet" component={WalletStack} />
      <Tab.Screen name="Profile" component={ProfileStack} />
    </Tab.Navigator>
  );
}

const styles = StyleSheet.create({
  tabLabel: { fontSize: 10, fontWeight: '500' },
  badge: { backgroundColor: '#F6465D', fontSize: 10 },
});
