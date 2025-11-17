import type { GenericAbortSignal } from 'axios';

import type {
	ApiResponse,
	Baggage,
	BaggageStatus,
	BaggageType,
	CreateBaggagePayload,
	Paginated,
	QueryOption,
	UpdateBaggagePayload,
} from '@/types';
// อย่าใช้ชื่อ ApiClient ตรง ๆ
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class BaggageService {
	private _client = ApiClient.getInstance();

	async getBaggages(
		option: QueryOption,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Baggage>>> {
		const url = buildUrl('/api/baggages', buildSearchParams(option));
		return this._client.get(url, { signal });
	}
	async createBaggage(
		payload: CreateBaggagePayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Baggage>> {
		return this._client.post('/api/baggages', payload, { signal });
	}
	async updateBaggage(
		id: number,
		payload: UpdateBaggagePayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Baggage>> {
		return this._client.patch(`/api/baggages/${id}`, payload, { signal });
	}
	async deleteBaggage(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete(`/api/baggages/${id}`, null, { signal });
	}
	async deleteBaggages(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete(`/api/baggages`, { ids }, { signal });
	}
	async getBaggageTypes(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<BaggageType>>> {
		const url = buildUrl('/api/baggage_types', buildSearchParams(option));
		return this._client.get(url, { signal });
	}
	async getBaggageStatuses(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<BaggageStatus>>> {
		const url = buildUrl('/api/baggage_statuses', buildSearchParams(option));
		return this._client.get(url, { signal });
	}
}

export const baggageService = new BaggageService();
