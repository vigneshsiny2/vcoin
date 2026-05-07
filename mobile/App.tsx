// ═══════════════════════════════════════════════════════════════════════════
// App.tsx — Entry Point
// ═══════════════════════════════════════════════════════════════════════════

import 'react-native-get-random-values';
import React, { useEffect } from 'react';
import { StatusBar, StyleSheet, Text, View } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { Provider } from 'react-redux';
import { NavigationContainer, DefaultTheme, DarkTheme } from '@react-navigation/native';
import * as SplashScreen from 'expo-splash-screen';
import { registerRootComponent } from 'expo';
import { store, useAppDispatch, useAppSelector } from '@store/index';
import { finishBootstrap, loadStoredAuthThunk } from '@store/slices/authSlice';
import { setAuthDispatcher, setToastDispatcher } from '@api/client';
import { logoutThunk } from '@store/slices/authSlice';
import { showToast } from '@store/slices/uiSlice';
import { ThemeProvider, useTheme } from '@theme/index';
import { wsService } from '@services/WebSocketService';
import { WS_BASE_URL } from '@constants/api';
import { deepLinkConfig } from '@navigation/DeepLinkConfig';
import RootNavigator from '@navigation/RootNavigator';
import ToastContainer from '@components/common/Toast';

// Prevent splash screen from auto-hiding before app mounts
// .catch() guards against Expo Go hot-reload rejections
SplashScreen.preventAutoHideAsync().catch(() => {});

// ── Wire Redux dispatchers into API client ────────────────────────────

setAuthDispatcher(() => {
  store.dispatch(logoutThunk());
});
setToastDispatcher((message: string) => {
  store.dispatch(showToast({ message, type: 'error', duration: 4000 }));
});

// ── Error Boundary ────────────────────────────────────────────────────

class AppErrorBoundary extends React.Component<
  { children: React.ReactNode },
  { error: Error | null }
> {
  constructor(props: { children: React.ReactNode }) {
    super(props);
    this.state = { error: null };
  }

  static getDerivedStateFromError(error: Error): { error: Error } {
    return { error };
  }

  componentDidCatch(error: Error): void {
    if (__DEV__) {
      console.error('App render error:', error);
    }
  }

  render(): React.ReactNode {
    if (!this.state.error) return this.props.children;
    return (
      <View style={errorStyles.root}>
        <Text style={errorStyles.title}>App Error</Text>
        <Text style={errorStyles.message}>{this.state.error.message}</Text>
      </View>
    );
  }
}

// Separate StyleSheet so ErrorBoundary has no TDZ dependency on const styles
const errorStyles = StyleSheet.create({
  root: { flex: 1, justifyContent: 'center', paddingHorizontal: 24, backgroundColor: '#0B0E11' },
  title: { color: '#F6465D', fontSize: 22, fontWeight: '700', marginBottom: 8, textAlign: 'center' },
  message: { color: '#EAECEF', fontSize: 14, textAlign: 'center' },
});

// ── Inner App (uses hooks, must be inside Provider) ───────────────────

function AppInner(): React.JSX.Element {
  const { colors, isDark } = useTheme();
  const dispatch = useAppDispatch();
  const isAuthenticated = useAppSelector((s) => s.auth.isAuthenticated);
  const isBootstrapping = useAppSelector((s) => s.auth.isBootstrapping);
  const accessToken = useAppSelector((s) => s.auth.tokens?.accessToken);

  // Load stored auth on mount
  useEffect(() => {
    dispatch(loadStoredAuthThunk());
  }, [dispatch]);

  // Fail-safe: if bootstrap hangs for 8s, unblock app
  useEffect(() => {
    if (!isBootstrapping) return;
    const timer = setTimeout(() => {
      dispatch(finishBootstrap());
    }, 8000);
    return () => clearTimeout(timer);
  }, [dispatch, isBootstrapping]);

  // Hide splash once bootstrap is complete
  useEffect(() => {
    if (!isBootstrapping) {
      SplashScreen.hideAsync().catch(() => {});
    }
  }, [isBootstrapping]);

  // Connect / disconnect WebSocket based on auth state
  useEffect(() => {
    if (isAuthenticated && accessToken) {
      wsService.connect(WS_BASE_URL, accessToken);
    } else {
      wsService.disconnect();
    }
    return () => wsService.disconnect();
  }, [isAuthenticated, accessToken]);

  const navTheme = isDark
    ? {
        ...DarkTheme,
        colors: {
          ...DarkTheme.colors,
          background: colors.background,
          card: colors.surface,
          text: colors.textPrimary,
          border: colors.border,
          primary: colors.primary,
        },
      }
    : {
        ...DefaultTheme,
        colors: {
          ...DefaultTheme.colors,
          background: colors.background,
          card: colors.surface,
          text: colors.textPrimary,
          border: colors.border,
          primary: colors.primary,
        },
      };

  return (
    <>
      <StatusBar
        barStyle={isDark ? 'light-content' : 'dark-content'}
        backgroundColor={colors.background}
      />
      <NavigationContainer
        theme={navTheme}
        linking={deepLinkConfig}
        onReady={() => {
          SplashScreen.hideAsync().catch(() => {});
        }}
      >
        <RootNavigator />
      </NavigationContainer>
      <ToastContainer />
    </>
  );
}

// ── Root export ───────────────────────────────────────────────────────

function App(): React.JSX.Element {
  return (
    <AppErrorBoundary>
      <GestureHandlerRootView style={styles.root}>
        <SafeAreaProvider>
          <Provider store={store}>
            <ThemeProvider>
              <AppInner />
            </ThemeProvider>
          </Provider>
        </SafeAreaProvider>
      </GestureHandlerRootView>
    </AppErrorBoundary>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1 },
});

// registerRootComponent handles AppRegistry for Expo with "main": "App.tsx"
registerRootComponent(App);
export default App;
