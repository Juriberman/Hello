import type { Booking } from './booking';
import type { Vehicle } from './vehicle';

export type Feedback = {
	id: number;
	created_at: string;
	updated_at: string;

	name: string;
	email: string;
	phonenumber: string;
	feedback_details: string;

	booking_id: number;
	booking: Booking;

	license_plate: string;
	vehicle: Vehicle;

	feedback_typename: string;
	feedback_type: FeedbackType;

	feedback_status_id: number;
	feedback_status: FeedbackStatus;
};

export type FeedbackType = {
	id: number;
	created_at: string;
	updated_at: string;

	name: string;
};

export type FeedbackStatus = {
	id: number;
	created_at: string;
	updated_at: string;

	name: string;
};

export type CreateFeedbackPayload = Omit<
	Feedback,
	'id' | 'created_at' | 'updated_at' | 'booking' | 'vehicle' | 'feedback_type' | 'feedback_status'
> & {};

export type UpdateFeedbackPayload = Partial<CreateFeedbackPayload>;
