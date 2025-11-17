import type { Passenger } from './passenger';
import type { TripStaff } from './staff';
import type { Trip } from './trip';
import type { User } from './user';
import type { Seat } from './vehicle';

export type Booking = {
	id: number;
	created_at: string;
	updated_at: string;

	trip_id: number;
	trip?: Trip;
	status: string;
	subtotal: number;
	discount_total: number;
	final_total: number;

	user_id?: number;
	user?: User;

	payment_id?: number;
	payment?: {
		payment_status?: string;
	};
};

export type CreateBookingPayload = Omit<
	Booking,
	'id' | 'created_at' | 'updated_at' | 'trip' | 'payment_id' | 'payment'
>;

export type UpdateBookingPayload = Partial<CreateBookingPayload>;

export const bookingStepOrder = [
	'search',
	'passenger-details',
	'seat-selection',
	'payment',
	'confirmation',
] as const;

export type BookingStep = (typeof bookingStepOrder)[number];

export type BookingState = {
	searchParams: {
		origin: string;
		destination: string;
		date: string;
		passengers: number;
	};

	availableTrips: Trip[];
	isSearching: boolean;
	searchError: string | null;

	selectedTrip: Trip | null;

	currentStep: BookingStep;

	passengers: PassengerInfo[];
	// Seat.id -> PassengerInfo.id
	seatAssignments: Record<number, string>;

	paymentMethod: string;
	paymentRef: string | null;

	bookingId: number;
	subtotal: number;
	discountTotal: number;
	finalTotal: number;

	promotionCode: string;
	discountText: string;
	discountValue: string;
};

export type PassengerInfo = {
	id: string;
	no: number;
	name: string;
	citizenID: string;
};

export type DraftBookingPayload = {
	trip_id: number;
	passengers: {
		seat_id: number;
		name: string;
		citizen_id: string;
	}[];
};

export type FinalizeBookingPayload = {
	promotion_code?: string;
};

export type BookingSeat = {
	id: number;
	created_at: string;
	updated_at: string;
	passenger_id: number;
	passenger?: Passenger;
	seat_id: number;
	seat: Seat;
};

export type BookingSummary = {
	booking: Booking;
	seats: BookingSeat[];
	staffs: TripStaff[];
};
