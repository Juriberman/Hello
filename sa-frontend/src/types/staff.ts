export type Staff = {
	id: number;
	created_at: string;
	updated_at: string;

	code: string;
	name: string;
	phone: string;
	email: string;
	position: string;
	salary: number;

	status_id: number;
	status: StaffStatus;
};

export type StaffStatus = {
	id: number;
	created_at: string;
	updated_at: string;
	status: string;
};

export type CreateStaffPayload = Omit<Staff, 'id' | 'created_at' | 'updated_at' | 'status'>;

export type UpdateStaffPayload = Partial<CreateStaffPayload>;

export type TripStaff = {
	trip_id: number;
	staff_id: number;
	staff: Staff;
	role: string;
	order: number;
	created_at: string;
	updated_at: string;
};
