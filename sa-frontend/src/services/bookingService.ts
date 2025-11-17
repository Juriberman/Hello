import type { GenericAbortSignal } from 'axios';

import {
	type ApiResponse,
	ApplyCodeResult,
	type Booking,
	type BookingSummary,
	type CreateBookingPayload,
	type DraftBookingPayload,
	type FinalizeBookingPayload,
	type Paginated,
	type QueryOption,
	type UpdateBookingPayload,
} from '@/types';
import { buildSearchParams, buildUrl } from '@/utils/api';

import { ApiClient } from './apiClient';

class BookingService {
	private _client = ApiClient.getInstance();

	async getBookings(
		option: Partial<QueryOption>,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Paginated<Booking>>> {
		const url = buildUrl('/api/bookings', buildSearchParams(option));
		return this._client.get(url, { signal });
	}

	async getBookingById(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<Booking>> {
		return this._client.get<Booking>(`/api/bookings/${id}`, { signal });
	}

	async createBooking(
		bookingData: CreateBookingPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Booking>> {
		const { ...data } = bookingData;
		return await this._client.post<Booking>('/api/bookings', data, { signal });
	}

	async updateBooking(
		id: number,
		bookingData: UpdateBookingPayload,
		signal?: GenericAbortSignal,
	): Promise<ApiResponse<Booking>> {
		return this._client.patch<Booking>(`/api/bookings/${id}`, bookingData, { signal });
	}

	async deleteBooking(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/bookings/${id}`, null, { signal });
	}

	async deleteBookings(ids: number[], signal?: GenericAbortSignal): Promise<ApiResponse<void>> {
		return this._client.delete<void>(`/api/bookings`, { ids }, { signal });
	}

	async getBookingSummary(id: number, signal?: GenericAbortSignal): Promise<ApiResponse<BookingSummary>> {
		return this._client.get(`/api/public/bookings/${id}/summary`, { signal });
	}

	// returns ref id
	async draftBooking(payload: DraftBookingPayload, signal?: GenericAbortSignal) {
		const result = await this._client.post<Booking>('/api/public/bookings', payload, { signal });
		if (!result.success) {
			console.error('new booking error', result);
			throw new Error(result.message);
		}
		return result.data;
	}

	async finalizeBooking(bookingId: number, payload: FinalizeBookingPayload) {
		return this._client.post<Booking>(`/api/public/bookings/${bookingId}`, {
			promotion_code: payload.promotion_code,
		});
	}

	async applyPromotionCode(bookingId: number, promotionCode: string) {
		return this._client.post<ApplyCodeResult>(`/api/public/bookings/${bookingId}/promotion/apply`, {
			code: promotionCode,
		});
	}
}

export const bookingService = new BookingService();
