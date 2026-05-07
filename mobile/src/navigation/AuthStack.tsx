// ═══════════════════════════════════════════════════════════════════════════
// Auth Stack Navigator
// ═══════════════════════════════════════════════════════════════════════════

import React from 'react';
import { View, Text, StyleSheet } from 'react-native';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import type { AuthStackParamList } from './types';
import LoginScreen from '@screens/auth/LoginScreen';
import RegisterScreen from '@screens/auth/RegisterScreen';
import TwoFAScreen from '@screens/auth/TwoFAScreen';

// ── Placeholder screens for routes not yet implemented ────────────────────

function ForgotPasswordPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Forgot Password</Text></View>;
}
function BiometricSetupPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Biometric Setup</Text></View>;
}
const ph = StyleSheet.create({
  c: { flex: 1, justifyContent: 'center', alignItems: 'center', backgroundColor: '#0B0E11' },
  t: { color: '#EAECEF', fontSize: 18 },
});

const Stack = createNativeStackNavigator<AuthStackParamList>();

export default function AuthStack(): React.JSX.Element {
  return (
    <Stack.Navigator
      initialRouteName="Login"
      screenOptions={{
        headerShown: false,
        animation: 'slide_from_right',
      }}
    >
      <Stack.Screen name="Login" component={LoginScreen} />
      <Stack.Screen name="Register" component={RegisterScreen} />
      <Stack.Screen name="TwoFA" component={TwoFAScreen} />
      <Stack.Screen name="ForgotPassword" component={ForgotPasswordPlaceholder} />
      <Stack.Screen name="BiometricSetup" component={BiometricSetupPlaceholder} />
    </Stack.Navigator>
  );
}
