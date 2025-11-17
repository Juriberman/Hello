import dayjs from 'dayjs';
import { useEffect, useRef } from 'react';

import type { SearchFormData } from '@/pages/booking/SearchPage/components/SelectTrip';
import type { BookingAction } from '@/providers/BookingProvider';
import { tripService } from '@/services/tripService';
import type { BookingState } from '@/types';
import { storage } from '@/utils/storage';

interface TripSearchParams {
	originId?: number;
	originProvince?: string;
	destinationId?: number;
	destinationProvince?: string;
	travelDate?: string; // YYYY-MM-DD format
	passengerCount?: number;
}

function parseStationSelection(value: string): { type: 'station' | 'province'; value: string | number } {
	const [type, arg] = value.split(':');
	return {
		type: type === 's' ? 'station' : 'province',
		value: type === 's' ? parseInt(arg) : arg,
	};
}

function convertFormDataToSearchParams(formData: SearchFormData): TripSearchParams {
	const params: TripSearchParams = {};

	// parse origin
	if (formData.origin) {
		const origin = parseStationSelection(formData.origin);
		if (origin.type === 'station') {
			params.originId = origin.value as number;
		} else {
			params.originProvince = origin.value as string;
		}
	}

	// parse destination
	if (formData.destination) {
		const destination = parseStationSelection(formData.destination);
		if (destination.type === 'station') {
			params.destinationId = destination.value as number;
		} else {
			params.destinationProvince = destination.value as string;
		}
	}

	// add date and passenger count
	if (formData.date) {
		params.travelDate = formData.date;
	}
	if (formData.passengers) {
		params.passengerCount = formData.passengers;
	}

	return params;
}

function buildTripSearchFilter(params: TripSearchParams): string {
	const filters: string[] = [];

	if (params.originId) {
		filters.push(`route.origin_id = ${params.originId}`);
	} else if (params.originProvince) {
		filters.push(`route.origin.province = '${params.originProvince}'`);
	}
	if (params.destinationId) {
		filters.push(`route.destination_id = ${params.destinationId}`);
	} else if (params.destinationProvince) {
		filters.push(`route.destination.province = '${params.destinationProvince}'`);
	}

	if (params.travelDate) {
		const now = dayjs();
		const isToday = dayjs(params.travelDate).isSame(now, 'day');
		const startOfDay = isToday ? now.format('YYYY-MM-DD HH:mm:ss') : `${params.travelDate} 00:00:00`;
		const endOfDay = `${params.travelDate} 23:59:59`;
		filters.push(`departure_timestamp >= '${startOfDay}' AND departure_timestamp <= '${endOfDay}'`);
	}

	if (params.passengerCount) {
		filters.push(`seat_count >= ${params.passengerCount}`);
	}

	return filters.join(' AND ');
}

type UseBookingEffectsProps = {
	state: BookingState;
	dispatch: React.Dispatch<BookingAction>;
};

export function useBookingEffects({ state, dispatch }: UseBookingEffectsProps) {
	const previousSearchParams = useRef(state.searchParams);
	const abortController = useRef<AbortController | null>(null);

	// persist state changes (debounced)
	useEffect(() => {
		const timeoutId = setTimeout(() => {
			storage.setBookingState(state);
		}, 1000);

		return () => clearTimeout(timeoutId);
	}, [state]);

	// clear search results when origin/destination changes
	useEffect(() => {
		const { origin, destination } = state.searchParams;
		const prev = previousSearchParams.current;

		if (origin !== prev.origin || destination !== prev.destination) {
			// clear previous results when locations change
			dispatch({
				type: 'SET_SEARCH_RESULTS',
				payload: { trips: [], isLoading: false, error: null },
			});

			// reset selected trip if locations changed
			if (state.selectedTrip) {
				dispatch({ type: 'CLEAR_SELECTION' });
			}
		}

		previousSearchParams.current = state.searchParams;
		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, [state.searchParams.origin, state.searchParams.destination, state.selectedTrip, dispatch]);

	const performSearch = async () => {
		try {
			abortController.current = new AbortController();

			dispatch({
				type: 'SET_SEARCH_RESULTS',
				payload: { trips: [], isLoading: true, error: null },
			});

			const searchParams = convertFormDataToSearchParams({
				origin: state.searchParams.origin,
				destination: state.searchParams.destination,
				date: state.searchParams.date,
				passengers: state.searchParams.passengers,
			});

			const filter = buildTripSearchFilter(searchParams);

			const result = await tripService.getTripsForBooking({
				pagination: { page: 0, page_size: 50 },
				filter,
				orders: [{ direction: 'ascend', column: 'departure_timestamp' }],
			});

			if (!result.success) {
				throw new Error(result.message);
			}

			dispatch({
				type: 'SET_SEARCH_RESULTS',
				payload: { trips: result.data.records, isLoading: false, error: null },
			});
		} catch (error) {
			if (error instanceof Error && error.name !== 'AbortError') {
				console.error('Search error:', error);
				dispatch({
					type: 'SET_SEARCH_RESULTS',
					payload: { trips: [], isLoading: false, error: 'เกิดข้อผิดพลาดในการค้นหา' },
				});
			}
		}
	};

	return { performSearch };
}
