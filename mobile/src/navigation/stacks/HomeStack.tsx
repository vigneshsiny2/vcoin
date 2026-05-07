import React from 'react';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import type { HomeStackParamList } from '../types';
import HomeScreen from '@screens/home/HomeScreen';
import { View, Text, StyleSheet } from 'react-native';

function NotificationsPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Notifications</Text></View>;
}
const ph = StyleSheet.create({ c: { flex: 1, justifyContent: 'center', alignItems: 'center', backgroundColor: '#0B0E11' }, t: { color: '#EAECEF', fontSize: 18 } });

const Stack = createNativeStackNavigator<HomeStackParamList>();

export default function HomeStack(): React.JSX.Element {
  return (
    <Stack.Navigator screenOptions={{ headerShown: false }}>
      <Stack.Screen name="HomeScreen" component={HomeScreen} />
      <Stack.Screen name="Notifications" component={NotificationsPlaceholder} />
    </Stack.Navigator>
  );
}
