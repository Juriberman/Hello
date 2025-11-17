import { type MapRecordToField } from '@/components/GenericDataTable';
import { type FetchFunction } from '@/hooks/useGenericData';
import { routeService } from '@/services/routeService';

export type MetaOption = { key: React.Key; value: number; label: string };

export type RouteFieldType = {
	id: number;
	origin_id: number;
	destination_id: number;

	distance_km: number;
	duration_hours: number;
};

export type RouteDataType = {
	key: React.Key;
	id: number;
	created_at: number;
	updated_at: number;

	origin: MetaOption;
	destination: MetaOption;

	distance_km: number;
	duration_hours: number;
};

export const mapRouteRecordToRouteField: MapRecordToField<RouteFieldType, RouteDataType> = (record) => {
	return [
		{ name: 'id', value: record.id },
		{ name: 'origin_id', value: record.origin.value },
		{ name: 'destination_id', value: record.destination.value },
		{ name: 'distance_km', value: record.distance_km },
		{ name: 'duration_hours', value: record.duration_hours },
	];
};

export const routeFetcher: FetchFunction<RouteDataType[]> = async (option, signal) => {
	const result = await routeService.getRoutes(option, signal);

	if (signal.aborted) {
		return;
	}

	if (!result.success) {
		throw new Error(result.message);
	}

	const data: RouteDataType[] = result.data.records.map((e) => ({
		key: e.id,
		id: e.id,
		origin: { key: e.origin.id, value: e.origin.id, label: e.origin.name },
		destination: { key: e.destination.id, value: e.destination.id, label: e.destination.name },
		distance_km: e.distance_km,
		duration_hours: e.duration_hours,
		created_at: new Date(e.created_at).valueOf(),
		updated_at: new Date(e.updated_at).valueOf(),
	}));

	return { data, total: result.data.pagination.total };
};
