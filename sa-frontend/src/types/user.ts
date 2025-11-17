import type { Passenger } from './passenger';
import type { Role } from './role';

export type User = {
	id: number;
	created_at: string;
	updated_at: string;

	email: string;
	roles: Role[] | null;

	passenger_id?: number;
	passenger?: Passenger;
};

export type CreateUserPayload = {
	email: string;
	password: string;
};

export type UpdateUserPayload = Partial<CreateUserPayload>;

export type UserProfile = {
	name: string;
	phone: string;
	email: string;
	citizen_id: string;
};

export type UpdateUserProfilePayload = UserProfile;
