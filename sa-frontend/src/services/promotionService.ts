import type { GenericAbortSignal } from 'axios';

import type { ApiResponse, Paginated, QueryOption } from '@/types';
import type { CreatePromotionPayload, Promotion, UpdatePromotionPayload } from '@/types/promotion';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class PromotionService {
	private _client = ApiClient.getInstance();

	async getPromotions(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Promotion>>> {
		const url = buildUrl('/api/promotions', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getPromotionById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Promotion>> {
		return this._client.get<Promotion>(`/api/promotions/${id}`, { signal });
	}

	async createPromotion(
		payload: CreatePromotionPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Promotion>> {
		return this._client.post<Promotion>('/api/promotions', payload, { signal });
	}

	async updatePromotion(
		id: number,
		payload: UpdatePromotionPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Promotion>> {
		return this._client.patch<Promotion>(`/api/promotions/${id}`, payload, { signal });
	}

	async deletePromotion(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/promotions/${id}`, null, { signal });
	}

	async deletePromotions(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>('/api/promotions', { ids }, { signal });
	}
}

export const promotionService = new PromotionService();
