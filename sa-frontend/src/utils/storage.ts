import type { BookingState, PassengerInfo, Trip, User } from '@/types';

export interface BookingStorageState {
	searchParams: BookingState['searchParams'];
	selectedTrip: Trip | null;
	passengers: PassengerInfo[];
	seatAssignments: Record<number, string>;
	paymentMethod: string;
	paymentRef: string | null;
	bookingId: number;
	subtotal: number;
	discountTotal: number;
	finalTotal: number;
	currentStep: BookingState['currentStep'];
	promotionCode: string;
	discountText: string;
	discountValue: string;
	timestamp: number;
}

class Storage {
	private readonly TOKEN_KEY = 'auth_token';
	private readonly USER_KEY = 'auth_user';
	private readonly BOOKING_KEY = 'booking_state';
	private readonly BOOKING_EXPIRY_TIME = 24 * 60 * 60 * 1000; // 24 hours

	setToken(token: string): void {
		localStorage.setItem(this.TOKEN_KEY, token);
	}

	getToken(): string | null {
		return localStorage.getItem(this.TOKEN_KEY);
	}

	removeToken(): void {
		localStorage.removeItem(this.TOKEN_KEY);
	}

	setUser(user: User): void {
		localStorage.setItem(this.USER_KEY, JSON.stringify(user));
	}

	getUser(): User | null {
		try {
			const userStr = localStorage.getItem(this.USER_KEY);
			return userStr ? JSON.parse(userStr) : null;
		} catch {
			// If parsing fails, remove the corrupted data
			this.removeUser();
			return null;
		}
	}

	setBookingState(state: BookingState): void {
		try {
			const storageState: BookingStorageState = {
				searchParams: state.searchParams,
				selectedTrip: state.selectedTrip,
				passengers: state.passengers,
				seatAssignments: state.seatAssignments,
				currentStep: state.currentStep,

				paymentMethod: state.paymentMethod,
				paymentRef: state.paymentRef,

				bookingId: state.bookingId,
				subtotal: state.subtotal,
				discountTotal: state.discountTotal,
				finalTotal: state.finalTotal,

				promotionCode: state.promotionCode,
				discountValue: state.discountValue,
				discountText: state.discountText,

				timestamp: Date.now(),
			};

			localStorage.setItem(this.BOOKING_KEY, JSON.stringify(storageState));
		} catch (error) {
			console.warn('Failed to save booking state:', error);
		}
	}

	getBookingState(): Partial<BookingState> | null {
		try {
			const stored = localStorage.getItem(this.BOOKING_KEY);
			if (!stored) return null;

			const storageState: BookingStorageState = JSON.parse(stored);

			if (Date.now() - storageState.timestamp > this.BOOKING_EXPIRY_TIME) {
				this.clear();
				return null;
			}

			return {
				searchParams: storageState.searchParams,
				selectedTrip: storageState.selectedTrip,
				passengers: storageState.passengers,
				currentStep: storageState.currentStep,
				seatAssignments: storageState.seatAssignments,

				paymentMethod: storageState.paymentMethod,
				paymentRef: storageState.paymentRef,

				bookingId: storageState.bookingId,
				subtotal: storageState.subtotal,
				discountTotal: storageState.discountTotal,
				finalTotal: storageState.finalTotal,

				promotionCode: storageState.promotionCode,
				discountValue: storageState.discountValue,
				discountText: storageState.discountText,
			};
		} catch (error) {
			console.warn('Failed to load booking state:', error);
			this.removeBookingState();
			return null;
		}
	}

	removeBookingState() {
		localStorage.removeItem(this.BOOKING_KEY);
	}

	removeUser(): void {
		localStorage.removeItem(this.USER_KEY);
	}

	clear(): void {
		this.removeToken();
		this.removeUser();
		this.removeBookingState();
	}
}

export const storage = new Storage();
