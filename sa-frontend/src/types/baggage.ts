import type { Passenger } from './passenger';
import type { Trip } from './trip';

export type Baggage = {
	id: number;
	created_at: string;
	updated_at: string;

	baggage_id: string;
	weight: number;

	passenger_id: number;
	passenger?: Passenger | null;

	trip_id: number | null;
	trip?: Trip | null;

	baggage_type_id: number;
	baggage_type?: BaggageType | null;

	baggage_status_id: number;
	baggage_status?: BaggageStatus | null;
};

export type BaggageType = {
	id: number;
	created_at: string;
	updated_at: string;
	// รองรับหลายแบบจาก API ของคุณ
	name?: string;
	type?: string;
	Type?: string; // เผื่อส่งตัวพิมพ์ใหญ่
};

export type BaggageStatus = {
	id: number;
	created_at: string;
	updated_at: string;
	// รองรับหลายแบบจาก API ของคุณ
	name?: string;
	status?: string;
	Status?: string; // เผื่อส่งตัวพิมพ์ใหญ่
};

export type CreateBaggagePayload = {
	baggage_id: string;
	weight: number;
	passenger_id: number;
	trip_id: number | null;
	baggage_type_id: number;
	baggage_status_id: number;
};

export type UpdateBaggagePayload = Partial<CreateBaggagePayload>;
