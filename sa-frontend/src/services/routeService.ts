import type { GenericAbortSignal } from 'axios';

import type {
	ApiResponse,
	CreateRoutePayload,
	Paginated,
	QueryOption,
	Route,
	UpdateRoutePayload,
} from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class RouteService {
	private _client = ApiClient.getInstance();

	async getRoutes(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Route>>> {
		const url = buildUrl('/api/routes', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getRouteById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Route>> {
		return this._client.get<Route>(`/api/routes/${id}`, { signal });
	}

	async createRoute(
		routeData: CreateRoutePayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Route>> {
		const { ...data } = routeData;
		return await this._client.post<Route>('/api/routes', data, { signal });
	}

	async updateRoute(
		id: number,
		routeData: UpdateRoutePayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Route>> {
		return this._client.patch<Route>(`/api/routes/${id}`, routeData, { signal });
	}

	async deleteRoute(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/routes/${id}`, null, { signal });
	}

	async deleteRoutes(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/routes`, { ids }, { signal });
	}

	async getRoutesForBooking(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Route>>> {
		const url = buildUrl('/api/public/routes', buildSearchParams(option));
		return this._client.get(url, { signal });
	}
}

export const routeService = new RouteService();
