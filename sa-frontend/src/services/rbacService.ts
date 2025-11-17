import type { GenericAbortSignal } from 'axios';

import type { ApiResponse, Permission } from '@/types';

import { ApiClient } from './apiClient';

class RBACService {
	private _client = ApiClient.getInstance();

	async assignRolesToUser(
		userId: number,
		rolesIds: number[],
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<null>> {
		const data = {
			role_ids: rolesIds,
		};
		return await this._client.post(`/api/rbac/users/${userId}/roles`, data, { signal });
	}

	async removeRoleFromUser(
		userId: number,
		roleId: number,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<null>> {
		return await this._client.delete(`/api/rbac/users/${userId}/roles/${roleId}`, null, {
			signal,
		});
	}

	async getUserPermissions(
		userId: number,
		rolesIds: number[],
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Permission>> {
		const data = {
			role_ids: rolesIds,
		};
		return await this._client.post(`/api/rbac/users/${userId}/permissions`, data, {
			signal,
		});
	}
}

export const rbacService = new RBACService();
