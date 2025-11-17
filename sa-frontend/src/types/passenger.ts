import type { User } from './user';

export type Passenger = {
	id: number;
	created_at: string;
	updated_at: string;

	name: string;
	phone: string;
	citizen_id: string;

	status_id: number;
	status: PassengerStatus;

	user_id?: number;
	user?: User;
};

export type CreatePassengerPayload = Omit<
	Passenger,
	'id' | 'created_at' | 'updated_at' | 'status' | 'user'
>;

export type UpdatePassengerPayload = Partial<CreatePassengerPayload>;

export type PassengerStatus = {
	id: number;
	created_at: string;
	updated_at: string;
	name: string;
};
