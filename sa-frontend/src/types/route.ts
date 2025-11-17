import type { Station } from './station';

export type Route = {
	id: number;
	created_at: string;
	updated_at: string;

	origin_id: number;
	origin: Station;

	destination_id: number;
	destination: Station;

	distance_km: number;
	duration_hours: number;
};

export type CreateRoutePayload = Omit<Route, 'id' | 'created_at' | 'updated_at' | 'origin' | 'destination'>;

export type UpdateRoutePayload = Partial<CreateRoutePayload>;
