import type { GenericAbortSignal } from 'axios';

import type {
	ApiResponse,
	CreateVehiclePayload,
	Paginated,
	QueryOption,
	UpdateVehiclePayload,
	Vehicle,
	VehicleStatus,
	VehicleType,
} from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class VehicleService {
	private _client = ApiClient.getInstance();

	async getVehicles(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Vehicle>>> {
		const url = buildUrl('/api/vehicles', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getVehicleById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Vehicle>> {
		return this._client.get(`/api/vehicles/${id}`, { signal });
	}

	async createVehicle(
		data: CreateVehiclePayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Vehicle>> {
		return this._client.post('/api/vehicles', data, { signal });
	}

	async updateVehicle(
		id: number,
		data: UpdateVehiclePayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Vehicle>> {
		return this._client.patch(`/api/vehicles/${id}`, data, { signal });
	}

	async deleteVehicle(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete(`/api/vehicles/${id}`, null, { signal });
	}

	async deleteVehicles(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete('/api/vehicles', { ids }, { signal });
	}

	async getVehicleTypes(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<VehicleType>>> {
		const url = buildUrl('/api/vehicle_types', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getVehicleStatuses(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<VehicleStatus>>> {
		const url = buildUrl('/api/vehicle_statuses', buildSearchParams(option));
		return this._client.get(url, { signal });
	}
}

export const vehicleService = new VehicleService();
