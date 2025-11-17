import type { GenericAbortSignal } from 'axios';

import type {
	ApiResponse,
	CreateStaffPayload,
	Paginated,
	QueryOption,
	Staff,
	StaffStatus,
	UpdateStaffPayload,
} from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class StaffService {
	private _client = ApiClient.getInstance();

	async getStaffs(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Staff>>> {
		const url = buildUrl('/api/staffs', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getStaffById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Staff>> {
		return this._client.get<Staff>(`/api/staffs/${id}`, { signal });
	}

	async createStaff(
		staffData: CreateStaffPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Staff>> {
		const { ...data } = staffData;
		return this._client.post<Staff>('/api/staffs', data, { signal });
	}

	async updateStaff(
		id: number,
		staffData: UpdateStaffPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Staff>> {
		return this._client.patch<Staff>(`/api/staffs/${id}`, staffData, { signal });
	}

	async deleteStaff(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/staffs/${id}`, null, { signal });
	}

	async deleteStaffs(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/staffs`, { ids }, { signal });
	}

	async getStaffStatuses(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<StaffStatus>>> {
		const url = buildUrl('/api/staff_statuses', buildSearchParams(option));
		return this._client.get(url, { signal });
	}
}

export const staffService = new StaffService();
