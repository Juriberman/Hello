import dayjs from 'dayjs';

import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { tripService } from '@/services/tripService';
import type { TripStatus } from '@/types/trip';

export type MetaOption = { key: React.Key; value: number; label: string };

export type TripFieldType = {
	id: number;
	route_id: number;
	vehicle_id: number;
	departure_timestamp: string;
	base_price: number;
	seat_count: number;
	driver_ids: number[];
	attendant_id: number | null;
};

export type TripDataType = {
	key: React.Key;
	id: number;
	route: MetaOption | null;
	vehicle: MetaOption | null;
	departure_timestamp: string;
	base_price: number;
	seat_count: number;
	status: TripStatus;
	created_at: number;
	updated_at: number;
	staff_assignments?: {
		staff_id: number;
		role: string;
	}[];
};

export const mapTripRecordToTripField: MapRecordToField<TripFieldType, TripDataType> = (rec) => {
	const driverIds = rec.staff_assignments
		? rec.staff_assignments.filter((s) => s.role === 'driver').map((s) => s.staff_id)
		: [];
	const attendant = rec.staff_assignments
		? rec.staff_assignments.find((s) => s.role === 'attendant')
		: null;
	return [
		{ name: 'id', value: rec.id },
		{ name: 'route_id', value: rec.route ? rec.route.value : null },
		{ name: 'vehicle_id', value: rec.vehicle ? rec.vehicle.value : null },
		{ name: 'driver_ids', value: driverIds },
		{ name: 'attendant_id', value: attendant?.staff_id || null },
		{ name: 'departure_timestamp', value: dayjs(rec.departure_timestamp) },
		{ name: 'base_price', value: rec.base_price },
		{ name: 'seat_count', value: rec.seat_count },
	];
};

export const tripFetcher: FetchFunction<TripDataType[]> = async (option, signal) => {
	const result = await tripService.getTrips(option, signal);

	if (signal.aborted) return;

	// เช็กสถานะสำเร็จตาม ApiResponse เดิม
	if (!result.success) throw new Error(result.message);

	// แปลงรายการรถ → แถวในตาราง
	const tripRows: TripDataType[] = result.data.records.map((v) => {
		const driverNames = v.staff_assignments
			? v.staff_assignments
					.filter((s) => s.role === 'driver')
					.map((s) => s.staff?.name)
					.join(', ')
			: '';
		const attendantName = v.staff_assignments
			? v.staff_assignments.find((s) => s.role === 'attendant')?.staff?.name || ''
			: '';
		return {
			key: v.id,
			id: v.id,
			route: {
				key: v.route.id,
				value: v.route.id,
				label: `${v.route.origin.name} -> ${v.route.destination.name}`,
			},
			vehicle: {
				key: v.vehicle.id,
				value: v.vehicle.id,
				label: v.vehicle.license_plate,
			},
			departure_timestamp: new Date(v.departure_timestamp).toLocaleString(),
			status: (v.status as TripStatus) ?? 'scheduled',
			base_price: v.base_price,
			seat_count: v.seat_count,
			created_at: new Date(v.created_at).valueOf(),
			updated_at: new Date(v.updated_at).valueOf(),
			staff_assignments: v.staff_assignments || [],
			driver_name: driverNames,
			attendant_name: attendantName,
		};
	});

	return {
		data: tripRows,
		total: result.data.pagination.total,
	};
};
