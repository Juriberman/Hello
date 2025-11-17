import React, { useCallback, useMemo, useState } from 'react';

import { AuthContext, type AuthState } from '@/contexts/AuthContext';
import { authService } from '@/services/authService';
import type { LoginCredentials, RegisterCredentials } from '@/types/auth';
import { storage } from '@/utils/storage';

interface AuthProviderProps {
	children: React.ReactNode;
}

const initialState: AuthState = {
	user: null,
	token: null,
	isAuthenticated: false,
	isLoading: false,
	error: null,
};

export const AuthProvider: React.FC<AuthProviderProps> = ({ children }) => {
	const [state, setState] = useState<AuthState>(() => {
		const token = storage.getToken();
		const user = storage.getUser();

		return {
			...initialState,
			user,
			token,
			isAuthenticated: !!(token && user),
		};
	});

	const login = useCallback(async (credentials: LoginCredentials): Promise<void> => {
		setState((prev) => ({ ...prev, isLoading: true, error: null }));

		try {
			const response = await authService.login(credentials);

			if (response.success) {
				const { user, token } = response.data;

				// Store in localStorage
				storage.setToken(token);
				storage.setUser(user);

				setState({
					user,
					token,
					isAuthenticated: true,
					isLoading: false,
					error: null,
				});
			} else {
				const errorMessage = response.message || 'Login failed';
				setState((prev) => ({
					...prev,
					isLoading: false,
					error: errorMessage,
				}));
				throw new Error(errorMessage, { cause: response.error });
			}
		} catch (error) {
			const errorMessage = error instanceof Error ? error.message : 'An unexpected error occurred';
			setState((prev) => ({
				...prev,
				isLoading: false,
				error: errorMessage,
			}));
			throw error;
		}
	}, []);

	const register = useCallback(async (credentials: RegisterCredentials): Promise<void> => {
		setState((prev) => ({ ...prev, isLoading: true, error: null }));

		try {
			const response = await authService.register(credentials);

			if (response.success) {
				setState((prev) => ({
					...prev,
					isLoading: false,
					error: null,
				}));
			} else {
				const errorMessage = response.message || 'Registration failed';
				setState((prev) => ({
					...prev,
					isLoading: false,
					error: errorMessage,
				}));
				throw new Error(errorMessage, { cause: response.error });
			}
		} catch (error) {
			const errorMessage = error instanceof Error ? error.message : 'An unexpected error occurred';
			setState((prev) => ({
				...prev,
				isLoading: false,
				error: errorMessage,
			}));
			throw error;
		}
	}, []);

	const logout = useCallback(async () => {
		setState((prev) => ({ ...prev, isLoading: true }));

		try {
			await authService.logout();
		} finally {
			storage.clear();
			setState(initialState);
		}
	}, []);

	const clearError = useCallback(() => {
		setState((prev) => ({ ...prev, error: null }));
	}, []);

	const contextValue = useMemo(
		() => ({
			...state,
			login,
			register,
			logout,
			clearError,
		}),
		[state, login, register, logout, clearError],
	);

	return <AuthContext.Provider value={contextValue}>{children}</AuthContext.Provider>;
};
