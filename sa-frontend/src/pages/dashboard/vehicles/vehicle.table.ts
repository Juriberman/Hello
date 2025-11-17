import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { vehicleService } from '@/services/vehicleService';

export type MetaOption = { key: React.Key; value: number; label: string };

export type VehicleFieldType = {
	id: number;
	license_plate: string;
	model: string;
	type_id: number;
	status_id: number;
	current_station_id?: number | null;
};

export type VehicleDataType = {
	key: React.Key;
	id: number;
	license_plate: string;
	model: string;
	type: MetaOption | null;
	status: MetaOption | null;
	current_station_id?: number | null;
	current_station_name?: string | null;
	created_at: number;
	updated_at: number;
};

export const mapVehicleRecordToVehicleField: MapRecordToField<VehicleFieldType, VehicleDataType> = (
	rec,
) => [
	{ name: 'id', value: rec.id },
	{ name: 'license_plate', value: rec.license_plate },
	{ name: 'model', value: rec.model },
	{ name: 'type_id', value: rec.type?.value },
	{ name: 'status_id', value: rec.status?.value },
	{ name: 'current_station_id', value: rec.current_station_id ?? null },
];

export const vehicleFetcher: FetchFunction<VehicleDataType[]> = async (option, signal) => {
	const result = await vehicleService.getVehicles(option, signal);

	if (signal.aborted) return;

	// เช็กสถานะสำเร็จตาม ApiResponse เดิม
	if (!result.success) throw new Error(result.message);

	// แปลงรายการรถ → แถวในตาราง
	const vehicleRows: VehicleDataType[] = result.data.records.map((v) => {
		return {
			key: v.id,
			id: v.id,
			license_plate: v.license_plate,
			model: v.model,
			type: {
				key: v.vehicle_type.id,
				value: v.vehicle_type.id,
				label: v.vehicle_type.type_name,
			},
			status: {
				key: v.vehicle_status.id,
				value: v.vehicle_status.id,
				label: v.vehicle_status.type_name,
			},
			current_station_id: v.current_station_id ?? null,
			current_station_name: v.current_station?.name ?? null,
			created_at: new Date(v.created_at).valueOf(),
			updated_at: new Date(v.updated_at).valueOf(),
		};
	});

	return {
		data: vehicleRows,
		total: result.data.pagination.total,
	};
};
