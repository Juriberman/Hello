import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { bookingService } from '@/services/bookingService';

export type MetaOption = { key: React.Key; value: number; label: string };

export type BookingFieldType = {
	id: number;
	trip_id: number;
	status: string;
	subtotal: number;
	discount_total: number;
};

export type BookingDataType = {
	key: React.Key;
	id: number;
	created_at: number;
	updated_at: number;

	trip_id: number;
	status: string;
	subtotal: number;
	discount_total: number;
	final_total: number;
	departure_at: number;

	user: {
		name: string;
		email: string;
	};

	payment: {
		status: string;
	};
	route: {
		origin_name: string;
		destination_name: string;
	};
};

export const mapBookingRecordToBookingField: MapRecordToField<BookingFieldType, BookingDataType> = (
	rec,
) => {
	return [
		{ name: 'id', value: rec.id },
		{ name: 'trip_id', value: rec.trip_id },
		{ name: 'status', value: rec.status },
		{ name: 'subtotal', value: rec.subtotal },
		{ name: 'discount_total', value: rec.discount_total },
	];
};

export const bookingFetcher: FetchFunction<BookingDataType[]> = async (option, signal) => {
	const result = await bookingService.getBookings(option, signal);

	if (signal.aborted) {
		return;
	}
	if (!result.success) {
		throw new Error(result.message);
	}

	const data: BookingDataType[] = result.data.records.map((e) => ({
		key: e.id,
		id: e.id,
		created_at: new Date(e.created_at).valueOf(),
		updated_at: new Date(e.updated_at).valueOf(),

		trip_id: e.trip_id,
		status: e.status,
		subtotal: e.subtotal,
		discount_total: e.discount_total,
		final_total: e.final_total,
		departure_at: new Date(e.trip?.departure_timestamp || 0).valueOf(),

		user: {
			name: e.user?.passenger?.name || 'unknown',
			email: e.user?.email || '',
		},

		route: {
			origin_name: e.trip?.route.origin.name || '',
			destination_name: e.trip?.route.destination.name || '',
		},

		payment: {
			status: e.payment?.payment_status || 'unknown',
		},
	}));

	return { data, total: result.data.pagination.total };
};
