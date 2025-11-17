import type { Permission } from './permission';

export type Role = {
	id: number;
	created_at: string;
	updated_at: string;

	name: string;
	description: string;
	permissions: Permission[] | null;
};
