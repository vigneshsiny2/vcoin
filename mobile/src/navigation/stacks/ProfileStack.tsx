import React from 'react';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import type { ProfileStackParamList } from '../types';
import { View, Text, StyleSheet } from 'react-native';

function ProfilePlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Profile</Text></View>;
}
function SecurityPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Security</Text></View>;
}
function SessionsPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Sessions</Text></View>;
}
function KYCPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>KYC</Text></View>;
}
function PriceAlertsPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Price Alerts</Text></View>;
}
function SettingsPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Settings</Text></View>;
}
const ph = StyleSheet.create({ c: { flex: 1, justifyContent: 'center', alignItems: 'center', backgroundColor: '#0B0E11' }, t: { color: '#EAECEF', fontSize: 18 } });

const Stack = createNativeStackNavigator<ProfileStackParamList>();

export default function ProfileStack(): React.JSX.Element {
  return (
    <Stack.Navigator screenOptions={{ headerShown: false }}>
      <Stack.Screen name="ProfileOverview" component={ProfilePlaceholder} />
      <Stack.Screen name="Security" component={SecurityPlaceholder} />
      <Stack.Screen name="Sessions" component={SessionsPlaceholder} />
      <Stack.Screen name="KYC" component={KYCPlaceholder} />
      <Stack.Screen name="PriceAlerts" component={PriceAlertsPlaceholder} />
      <Stack.Screen name="Settings" component={SettingsPlaceholder} />
    </Stack.Navigator>
  );
}

