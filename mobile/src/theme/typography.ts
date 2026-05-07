// ═══════════════════════════════════════════════════════════════════════════
// Theme — Typography
// ═══════════════════════════════════════════════════════════════════════════

export const fontSizes = {
    xs: 10,
    sm: 12,
    md: 14,
    lg: 16,
    xl: 18,
    xxl: 24,
    xxxl: 32,
} as const;

export const fontWeights = {
    regular: '400' as const,
    medium: '500' as const,
    semibold: '600' as const,
    bold: '700' as const,
};

export const lineHeights = {
    xs: 14,
    sm: 16,
    md: 20,
    lg: 24,
    xl: 26,
    xxl: 32,
    xxxl: 42,
} as const;

export const typography = {
    fontSizes,
    fontWeights,
    lineHeights,
} as const;
