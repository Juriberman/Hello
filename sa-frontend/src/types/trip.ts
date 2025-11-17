import type { Route } from './route';
import type { Vehicle } from './vehicle';

export type TripStatus = 'scheduled' | 'in_progress' | 'completed' | 'canceled';

export type Trip = {
	id: number;
	created_at: string;
	updated_at: string;

	route_id: number;
	route: Route;
	vehicle_id: number;
	vehicle: Vehicle;
	departure_timestamp: string;
	base_price: number;
	seat_count: number;
	status?: TripStatus;
	staff_assignments?: {
		staff_id: number;
		role: string;
		staff?: { id: number; name: string };
	}[];
	driver_name?: string;
	attendant_name?: string;
};

export type CreateTripPayload = Omit<Trip, 'id' | 'created_at' | 'updated_at' | 'route' | 'vehicle'> & {
	driver_ids: number[];
	attendant_id: number | null;
};

export type UpdateTripPayload = Partial<CreateTripPayload>;

export type SpaceSlot = {
	type: 'space';
};

export type SeatSlot = {
	type: 'seat';
	id: number;
	name: string;
	status: string;
};

export type SeatRow = {
	row: number;
	slots: (SeatSlot | SpaceSlot)[];
};

export type SeatLayout = {
	rows: number;
	seatsPerRow: number;
	layout: SeatRow[];
};
