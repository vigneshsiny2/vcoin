import React from 'react';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import type { FuturesStackParamList } from '../types';
import { View, Text, StyleSheet } from 'react-native';

function FuturesListPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Futures Markets</Text></View>;
}
function FuturesTradingPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Futures Trading</Text></View>;
}
const ph = StyleSheet.create({ c: { flex: 1, justifyContent: 'center', alignItems: 'center', backgroundColor: '#0B0E11' }, t: { color: '#EAECEF', fontSize: 18 } });

const Stack = createNativeStackNavigator<FuturesStackParamList>();

export default function FuturesStack(): React.JSX.Element {
  return (
    <Stack.Navigator screenOptions={{ headerShown: false }}>
      <Stack.Screen name="FuturesList" component={FuturesListPlaceholder} />
      <Stack.Screen name="FuturesTrading" component={FuturesTradingPlaceholder} />
    </Stack.Navigator>
  );
}
