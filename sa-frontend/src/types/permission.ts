export type Permission = {
	id: number;
	created_at: string;
	updated_at: string;

	name: string;
	resource: string;
	action: string;
	description: string;
};
