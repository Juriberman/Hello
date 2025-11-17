import type { GenericAbortSignal } from 'axios';

import type {
	ApiResponse,
	CreatePassengerPayload,
	Paginated,
	Passenger,
	PassengerStatus,
	QueryOption,
	UpdatePassengerPayload,
} from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class PassengerService {
	private _client = ApiClient.getInstance();

	async getPassengers(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Passenger>>> {
		const url = buildUrl('/api/passengers', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getPassengerById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Passenger>> {
		return this._client.get<Passenger>(`/api/passengers/${id}`, { signal });
	}

	async createPassenger(
		passengerData: CreatePassengerPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Passenger>> {
		const { ...data } = passengerData;
		return await this._client.post<Passenger>('/api/passengers', data, { signal });
	}

	async updatePassenger(
		id: number,
		passengerData: UpdatePassengerPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Passenger>> {
		return this._client.patch<Passenger>(`/api/passengers/${id}`, passengerData, { signal });
	}

	async deletePassenger(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/passengers/${id}`, null, { signal });
	}

	async deletePassengers(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/passengers`, { ids }, { signal });
	}

	async getPassengerStatuses(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<PassengerStatus>>> {
		const url = buildUrl('/api/passenger_statuses', buildSearchParams(option));
		return this._client.get(url, { signal });
	}
}

export const passengerService = new PassengerService();
