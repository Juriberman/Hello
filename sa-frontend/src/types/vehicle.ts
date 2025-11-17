import type { Station } from './station';

export type Vehicle = {
	id: number;
	created_at: string;
	updated_at: string;

	license_plate: string;
	model: string;
	type_id: number;
	vehicle_type: VehicleType;
	status_id: number;
	vehicle_status: VehicleStatus;
	current_station_id?: number | null;
	current_station?: Station | null;
};

export type VehicleType = {
	id: number;
	created_at: string;
	updated_at: string;

	type_name: string;
};

export type VehicleStatus = {
	id: number;
	created_at: string;
	updated_at: string;

	type_name: string;
};

export type CreateVehiclePayload = Omit<
	Vehicle,
	'id' | 'created_at' | 'updated_at' | 'vehicle_type' | 'vehicle_status' | 'current_station'
>;

export type UpdateVehiclePayload = Partial<CreateVehiclePayload>;

export type Seat = {
	id: number;
	created_at: string;
	updated_at: string;
	name: string;
	vehicle_id: number;
	vehicle: Vehicle | null;
};
