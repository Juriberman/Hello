import type { GenericAbortSignal } from 'axios';

import type {
	ApiResponse,
	CreateStationPayload,
	Paginated,
	QueryOption,
	Station,
	UpdateStationPayload,
} from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class StationService {
	private _client = ApiClient.getInstance();

	async getStations(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Station>>> {
		const url = buildUrl('/api/stations', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getStationById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Station>> {
		return this._client.get<Station>(`/api/stations/${id}`, { signal });
	}

	async createStation(
		stationData: CreateStationPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Station>> {
		const { ...data } = stationData;
		return await this._client.post<Station>('/api/stations', data, { signal });
	}

	async updateStation(
		id: number,
		stationData: UpdateStationPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Station>> {
		return this._client.patch<Station>(`/api/stations/${id}`, stationData, { signal });
	}

	async deleteStation(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/stations/${id}`, null, { signal });
	}

	async deleteStations(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/stations`, { ids }, { signal });
	}
}

export const stationService = new StationService();
