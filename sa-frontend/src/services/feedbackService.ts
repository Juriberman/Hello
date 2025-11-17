import type { GenericAbortSignal } from 'axios';

import type {
	ApiResponse,
	CreateFeedbackPayload,
	Feedback,
	FeedbackStatus,
	FeedbackType,
	Paginated,
	QueryOption,
	UpdateFeedbackPayload,
} from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class FeedbackService {
	private _client = ApiClient.getInstance();

	async getFeedbacks(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Feedback>>> {
		const url = buildUrl('/api/feedbacks', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getFeedbackById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Feedback>> {
		return this._client.get<Feedback>(`/api/feedbacks/${id}`, { signal });
	}

	async createFeedback(
		feedbackData: CreateFeedbackPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Feedback>> {
		const { ...data } = feedbackData;
		return await this._client.post<Feedback>('/api/feedbacks', data, { signal });
	}

	async updateFeedback(
		id: number,
		feedbackData: UpdateFeedbackPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Feedback>> {
		return this._client.patch<Feedback>(`/api/feedbacks/${id}`, feedbackData, { signal });
	}

	async deleteFeedback(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/feedbacks/${id}`, null, { signal });
	}

	async deleteFeedbacks(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/feedbacks`, { ids }, { signal });
	}

	async getFeedbackTypes(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<FeedbackType>>> {
		const url = buildUrl('/api/feedback_types', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getFeedbackStatuses(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<FeedbackStatus>>> {
		const url = buildUrl('/api/feedback_statuses', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async sendFeedback(payload: unknown, signal?: GenericAbortSignal) {
		return this._client.post('/api/public/feedbacks', payload, { signal });
	}
}

export const feedbackService = new FeedbackService();
