import type { GenericAbortSignal } from 'axios';

import type { ApiResponse, Paginated, QueryOption, Role } from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class RoleService {
	private _client = ApiClient.getInstance();

	async createRole(roleData: { name: string }, signal?: GenericAbortSignal): Promise<ApiResponse<Role>> {
		return this._client.post('/api/roles', roleData, { signal });
	}

	async getRoleById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Role>> {
		return this._client.get(`/api/roles/${id}`, { signal });
	}

	async getRoles(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Role>>> {
		const url = buildUrl('/api/roles', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async updateRole(
		id: number,
		roleData: { name?: string; description?: string },
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Role>> {
		return this._client.patch(`/api/roles/${id}`, roleData, { signal });
	}

	async deleteRole(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<null>> {
		return this._client.delete(`/api/roles/${id}`, null, { signal });
	}

	async assignPermission(roleId: number, permissionIds: number[], signal?: GenericAbortSignal) {
		const data = {
			permission_ids: permissionIds,
		};
		return await this._client.post(`/api/roles/${roleId}/permissions`, data, {
			signal,
		});
	}
}

export const roleService = new RoleService();
