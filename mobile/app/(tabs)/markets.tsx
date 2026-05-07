import React from 'react';
import { View, Text, StyleSheet } from 'react-native';
export default function MarketsListPlaceholder() { return <View style={ph.c}><Text style={ph.t}>Markets</Text></View>; }
const ph = StyleSheet.create({ c: { flex: 1, justifyContent: 'center', alignItems: 'center', backgroundColor: '#0B0E11' }, t: { color: '#EAECEF', fontSize: 18 } });
