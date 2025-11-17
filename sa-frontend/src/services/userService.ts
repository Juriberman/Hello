import type { GenericAbortSignal } from 'axios';

import type {
	ApiResponse,
	Booking,
	CreateUserPayload,
	Paginated,
	QueryOption,
	UpdateUserPayload,
	UpdateUserProfilePayload,
	User,
	UserProfile,
} from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class UserService {
	private _client = ApiClient.getInstance();

	async getUsers(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<User>>> {
		const url = buildUrl('/api/users', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getUserById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<User>> {
		return this._client.get<User>(`/api/users/${id}`, { signal });
	}

	async createUser(userData: CreateUserPayload, signal?: GenericAbortSignal): Promise<ApiResponse<User>> {
		const { ...data } = userData;
		return await this._client.post<User>('/api/users', data, { signal });
	}

	async updateUser(
		id: number,
		userData: UpdateUserPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<User>> {
		return this._client.patch<User>(`/api/users/${id}`, userData, { signal });
	}

	async deleteUser(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/users/${id}`, null, { signal });
	}

	async deleteUsers(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/users`, { ids }, { signal });
	}

	async getProfile(signal?: GenericAbortSignal): Promise<ApiResponse<UserProfile>> {
		return this._client.get(`/api/users/profile`, { signal });
	}

	async updateProfile(
		updates: UpdateUserProfilePayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<UserProfile>> {
		return this._client.put(`/api/users/profile`, { ...updates }, { signal });
	}

	async getBookings(signal?: GenericAbortSignal) {
		return this._client.get<Booking[]>(`/api/users/bookings`, { signal });
	}
}

export const userService = new UserService();
