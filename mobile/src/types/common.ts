// ═══════════════════════════════════════════════════════════════════════════
// Common / Shared Types
// ═══════════════════════════════════════════════════════════════════════════

export interface APIResponse<T> {
    data: T;
    timestamp: number;
}

export interface APIError {
    error: {
        code: string;
        message: string;
    };
}

export interface PaginatedResponse<T> {
    data: T[];
    total: number;
    limit: number;
    offset: number;
}

export interface Toast {
    id: string;
    message: string;
    type: 'success' | 'error' | 'warning' | 'info';
    duration: number;
}

export interface SelectOption {
    label: string;
    value: string;
}
