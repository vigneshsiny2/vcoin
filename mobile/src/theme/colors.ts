// ═══════════════════════════════════════════════════════════════════════════
// Theme — Color Schemes
// ═══════════════════════════════════════════════════════════════════════════

export interface ColorScheme {
    background: string;
    surface: string;
    surfaceVariant: string;
    surfaceElevated: string;
    primary: string;
    primaryDark: string;
    primaryLight: string;
    success: string;
    successLight: string;
    danger: string;
    dangerLight: string;
    warning: string;
    warningLight: string;
    info: string;
    infoLight: string;
    textPrimary: string;
    textSecondary: string;
    textMuted: string;
    textDisabled: string;
    textInverse: string;
    border: string;
    borderLight: string;
    overlay: string;
    shadow: string;
    skeleton: string;
    skeletonHighlight: string;
    tabBarBackground: string;
    tabBarBorder: string;
    tabBarActive: string;
    tabBarInactive: string;
}

export const darkColors: ColorScheme = {
    background: '#0B0E11',
    surface: '#1E2329',
    surfaceVariant: '#2B3139',
    surfaceElevated: '#363C45',
    primary: '#F0B90B',
    primaryDark: '#C99A09',
    primaryLight: 'rgba(240,185,11,0.15)',
    success: '#0ECB81',
    successLight: 'rgba(14,203,129,0.12)',
    danger: '#F6465D',
    dangerLight: 'rgba(246,70,93,0.12)',
    warning: '#FF9F0A',
    warningLight: 'rgba(255,159,10,0.12)',
    info: '#3772FF',
    infoLight: 'rgba(55,114,255,0.12)',
    textPrimary: '#EAECEF',
    textSecondary: '#848E9C',
    textMuted: '#5E6673',
    textDisabled: '#3D4349',
    textInverse: '#0B0E11',
    border: '#2B3139',
    borderLight: '#363C45',
    overlay: 'rgba(0,0,0,0.75)',
    shadow: 'rgba(0,0,0,0.5)',
    skeleton: '#2B3139',
    skeletonHighlight: '#363C45',
    tabBarBackground: '#1E2329',
    tabBarBorder: '#2B3139',
    tabBarActive: '#F0B90B',
    tabBarInactive: '#5E6673',
};

export const lightColors: ColorScheme = {
    background: '#FAFAFA',
    surface: '#FFFFFF',
    surfaceVariant: '#F5F5F5',
    surfaceElevated: '#EBEBEB',
    primary: '#F0B90B',
    primaryDark: '#C99A09',
    primaryLight: 'rgba(240,185,11,0.1)',
    success: '#03A66D',
    successLight: 'rgba(3,166,109,0.1)',
    danger: '#CF304A',
    dangerLight: 'rgba(207,48,74,0.1)',
    warning: '#FF9F0A',
    warningLight: 'rgba(255,159,10,0.12)',
    info: '#3772FF',
    infoLight: 'rgba(55,114,255,0.12)',
    textPrimary: '#1E2329',
    textSecondary: '#707A8A',
    textMuted: '#B7BDC6',
    textDisabled: '#DEDEDE',
    textInverse: '#FFFFFF',
    border: '#EAECEF',
    borderLight: '#F0F0F0',
    overlay: 'rgba(0,0,0,0.5)',
    shadow: 'rgba(0,0,0,0.15)',
    skeleton: '#EAECEF',
    skeletonHighlight: '#F5F5F5',
    tabBarBackground: '#FFFFFF',
    tabBarBorder: '#EAECEF',
    tabBarActive: '#F0B90B',
    tabBarInactive: '#B7BDC6',
};
