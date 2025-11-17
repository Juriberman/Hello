import type { GenericAbortSignal } from 'axios';

import type { ApiResponse, Paginated, Permission, QueryOption } from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class PermissionService {
	private _client = ApiClient.getInstance();

	async getPermissions(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Permission>>> {
		const url = buildUrl('/api/permissions', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getPermissionById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Permission>> {
		return this._client.get<Permission>(`/api/permissions/${id}`, { signal });
	}
}

export const permissionService = new PermissionService();
