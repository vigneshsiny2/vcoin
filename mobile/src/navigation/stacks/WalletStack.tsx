import React from 'react';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import type { WalletStackParamList } from '../types';
import WalletScreen from '@screens/wallet/WalletScreen';
import DepositScreen from '@screens/wallet/DepositScreen';
import WithdrawScreen from '@screens/wallet/WithdrawScreen';
import { View, Text, StyleSheet } from 'react-native';

function TransactionHistoryPlaceholder(): React.JSX.Element {
  return <View style={ph.c}><Text style={ph.t}>Transaction History</Text></View>;
}
const ph = StyleSheet.create({ c: { flex: 1, justifyContent: 'center', alignItems: 'center', backgroundColor: '#0B0E11' }, t: { color: '#EAECEF', fontSize: 18 } });

const Stack = createNativeStackNavigator<WalletStackParamList>();

export default function WalletStack(): React.JSX.Element {
  return (
    <Stack.Navigator screenOptions={{ headerShown: false }}>
      <Stack.Screen name="WalletOverview" component={WalletScreen} />
      <Stack.Screen name="Deposit" component={DepositScreen} />
      <Stack.Screen name="Withdraw" component={WithdrawScreen} />
      <Stack.Screen name="TransactionHistory" component={TransactionHistoryPlaceholder} />
    </Stack.Navigator>
  );
}

