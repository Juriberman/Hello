import type { ApiResponse, LoginCredentials, RegisterCredentials, User } from '@/types';

import { ApiClient } from './apiClient';

export interface LoginResponse {
	user: User;
	token: string;
}

class AuthService {
	private _client = ApiClient.getInstance();

	async login(credentials: LoginCredentials): Promise<ApiResponse<LoginResponse>> {
		return this._client.post<LoginResponse>('/auth/login', credentials);
	}

	async register(credentials: RegisterCredentials): Promise<ApiResponse<LoginResponse>> {
		const { ...registerData } = credentials;
		return this._client.post<LoginResponse>('/auth/register', registerData);
	}

	// session implemented in jwt so there is no logout logic...
	async logout() {}
}

export const authService = new AuthService();
