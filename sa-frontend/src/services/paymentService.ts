import type { GenericAbortSignal } from 'axios';

import type { ApiResponse, Paginated, Payment, QueryOption, UpdatePaymentPayload } from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class PaymentService {
	private _client = ApiClient.getInstance();

	async getPayments(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Payment>>> {
		const url = buildUrl('/api/payments', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getPaymentById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Payment>> {
		return this._client.get<Payment>(`/api/payments/${id}`, { signal });
	}

	async updatePayment(
		id: number,
		payload: UpdatePaymentPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Payment>> {
		return this._client.patch<Payment>(`/api/payments/${id}`, payload, { signal });
	}

	async deletePayment(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/payments/${id}`, null, { signal });
	}

	async createPaymentForBooking(
		bookingId: number,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Payment>> {
		return this._client.post<Payment>(`/api/public/bookings/${bookingId}/payments`, {}, { signal });
	}
}

export const paymentService = new PaymentService();
