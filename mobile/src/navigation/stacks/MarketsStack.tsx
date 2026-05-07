import React from 'react';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import type { MarketsStackParamList } from '../types';
import TradingScreen from '@screens/trading/TradingScreen';

// Placeholder for MarketsList — will be implemented in next split
import { View, Text, StyleSheet } from 'react-native';
function MarketsListPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Markets</Text></View>;
}
function OrderDetailPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Order Detail</Text></View>;
}
const ph = StyleSheet.create({ c: { flex: 1, justifyContent: 'center', alignItems: 'center', backgroundColor: '#0B0E11' }, t: { color: '#EAECEF', fontSize: 18 } });

const Stack = createNativeStackNavigator<MarketsStackParamList>();

export default function MarketsStack(): React.JSX.Element {
  return (
    <Stack.Navigator screenOptions={{ headerShown: false }}>
      <Stack.Screen name="MarketsList" component={MarketsListPlaceholder} />
      <Stack.Screen name="Trading" component={TradingScreen} />
      <Stack.Screen name="OrderDetail" component={OrderDetailPlaceholder} />
    </Stack.Navigator>
  );
}

