export type Station = {
	id: number;
	created_at: string;
	updated_at: string;

	name: string;
	province: string;
};

export type CreateStationPayload = Omit<Station, 'id' | 'created_at' | 'updated_at'>;

export type UpdateStationPayload = Partial<CreateStationPayload>;
