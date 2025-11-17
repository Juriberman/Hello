import { createContext } from 'react';

import type { LoginCredentials, RegisterCredentials, User } from '@/types';

export type AuthState = {
	user: User | null;
	token: string | null;
	isAuthenticated: boolean;
	isLoading: boolean;
	error: string | null;
};

export interface AuthContextType extends AuthState {
	login: (credentials: LoginCredentials) => Promise<void>;
	register: (credentials: RegisterCredentials) => Promise<void>;
	logout: () => void;
	clearError: () => void;
}

export const AuthContext = createContext<AuthContextType | null>(null);
