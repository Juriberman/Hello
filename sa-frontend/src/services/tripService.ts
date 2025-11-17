import type { GenericAbortSignal } from 'axios';
import dayjs from 'dayjs';

import type {
	ApiResponse,
	CreateTripPayload,
	Paginated,
	QueryOption,
	SeatLayout,
	Trip,
	UpdateTripPayload,
} from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class TripService {
	private _client = ApiClient.getInstance();

	async getTrips(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Trip>>> {
		const url = buildUrl('/api/trips', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getTripById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Trip>> {
		return this._client.get<Trip>(`/api/trips/${id}`, { signal });
	}

	async createTrip(tripData: CreateTripPayload, signal?: GenericAbortSignal): Promise<ApiResponse<Trip>> {
		tripData.departure_timestamp = dayjs(tripData.departure_timestamp).format('YYYY-MM-DDTHH:mm:ssZ');
		return await this._client.post<Trip>('/api/trips', tripData, { signal });
	}

	async updateTrip(
		id: number,
		tripData: UpdateTripPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Trip>> {
		if (tripData.departure_timestamp) {
			tripData.departure_timestamp = dayjs(tripData.departure_timestamp).format('YYYY-MM-DDTHH:mm:ssZ');
		}
		return this._client.patch<Trip>(`/api/trips/${id}`, tripData, { signal });
	}

	async deleteTrip(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/trips/${id}`, null, { signal });
	}

	async deleteTrips(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/trips`, { ids }, { signal });
	}
	async startTrip(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.post<void>(`/api/trips/${id}/start`, null, { signal });
	}

	async completeTrip(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.post<void>(`/api/trips/${id}/complete`, null, { signal });
	}

	async cancelTrip(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.post<void>(`/api/trips/${id}/cancel`, null, { signal });
	}
	async getTripsForBooking(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Trip>>> {
		const url = buildUrl('/api/public/trips', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getSeatLayoutForBooking(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<SeatLayout>> {
		return this._client.get(`/api/public/trips/${id}/seat-layout`, { signal });
	}
}

export const tripService = new TripService();
