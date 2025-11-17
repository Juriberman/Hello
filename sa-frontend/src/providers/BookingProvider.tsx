import { useReducer } from 'react';

import { BookingContext } from '@/contexts/BookingContext';
import { useBookingEffects } from '@/hooks/useBookingEffects';
import { type BookingState, type BookingStep, type PassengerInfo, type Trip } from '@/types';
import { storage } from '@/utils/storage';

// eslint-disable-next-line react-refresh/only-export-components
export const STEP_ROUTES: Record<BookingStep, string> = {
	search: '/booking/search',
	'passenger-details': '/booking/passengers',
	'seat-selection': '/booking/seat-selection',
	payment: '/booking/payment',
	confirmation: '/booking/confirmation',
};

// eslint-disable-next-line react-refresh/only-export-components
export const ROUTE_STEPS: Record<string, BookingStep> = {
	'/booking/search': 'search',
	'/booking/passengers': 'passenger-details',
	'/booking/seat-selection': 'seat-selection',
	'/booking/payment': 'payment',
	'/booking/confirmation': 'confirmation',
};

const defaultState: BookingState = {
	searchParams: {
		origin: '',
		destination: '',
		date: '',
		passengers: 1,
	},
	availableTrips: [],
	isSearching: false,
	searchError: null,
	selectedTrip: null,
	currentStep: 'search',
	passengers: [],
	seatAssignments: {},

	paymentMethod: '',
	paymentRef: null,

	bookingId: 0,
	subtotal: 0,
	discountTotal: 0,
	finalTotal: 0,

	promotionCode: '',
	discountText: '',
	discountValue: '',
};

function bookingReducer(state: BookingState, action: BookingAction): BookingState {
	switch (action.type) {
		case 'SET_SEARCH_PARAMS':
			return {
				...state,
				searchParams: { ...state.searchParams, ...action.payload },
			};

		case 'SET_SEARCH_RESULTS':
			return {
				...state,
				availableTrips: action.payload.trips,
				isSearching: action.payload.isLoading,
				searchError: action.payload.error,
			};

		case 'SELECT_TRIP': {
			const { trip, initialPaseengerInfo = [] } = action.payload;

			const passengers: PassengerInfo[] = Array.from(Array(state.searchParams.passengers), (_, i) => ({
				id: `passenger-${i + 1}`,
				no: i + 1,
				name: initialPaseengerInfo[i]?.name || '',
				citizenID: initialPaseengerInfo[i]?.citizenID || '',
			}));

			const subtotal = trip.base_price * state.searchParams.passengers;

			return {
				...state,
				selectedTrip: trip,
				passengers,
				seatAssignments: {},

				paymentMethod: '',
				paymentRef: null,

				bookingId: 0,
				subtotal: subtotal,
				discountTotal: 0,
				finalTotal: subtotal,

				promotionCode: '',
				discountText: '',
				discountValue: '',

				currentStep: 'passenger-details',
			};
		}

		case 'CLEAR_SELECTION':
			return {
				...state,
				selectedTrip: null,
				passengers: [],
				seatAssignments: {},

				paymentMethod: '',
				paymentRef: null,

				bookingId: 0,
				subtotal: 0,
				discountTotal: 0,
				finalTotal: 0,

				promotionCode: '',
				discountText: '',
				discountValue: '',

				currentStep: 'search',
			};

		case 'SET_STEP':
			return { ...state, currentStep: action.payload };

		case 'UPDATE_PASSENGER': {
			const updatedPassengers = [...state.passengers];
			updatedPassengers[action.payload.index] = action.payload.passenger;
			return { ...state, passengers: updatedPassengers };
		}

		case 'UPDATE_SEAT_ASSIGNMENT': {
			const { seatId, passengerId } = action.payload;
			const newAssignments = { ...state.seatAssignments };

			// remove passenger from any other seat
			for (const seat in newAssignments) {
				// js moment
				if (newAssignments?.[seat] === passengerId) {
					delete newAssignments?.[seat];
				}
			}

			// assign passenger to new seat
			if (passengerId) {
				newAssignments[seatId] = passengerId;
			} else {
				delete newAssignments?.[seatId];
			}

			return { ...state, seatAssignments: newAssignments };
		}

		case 'SET_PAYMENT_METHOD':
			return { ...state, paymentMethod: action.payload };

		case 'SET_PAYMENT_REF':
			return { ...state, paymentRef: action.payload };

		case 'SET_BOOKING_DETAILS':
			return {
				...state,
				subtotal: action.payload.subtotal,
				finalTotal: action.payload.finalTotal,
				discountTotal: action.payload.discountTotal,
				bookingId: action.payload.bookingId,
			};

		case 'SET_PROMOTION_DETAILS':
			return {
				...state,
				promotionCode: action.payload.code,
				discountValue: action.payload.discountValue,
				discountText: action.payload.discountText,
			};

		case 'RESTORE_STATE':
			return { ...state, ...action.payload };

		case 'RESET_BOOKING':
			storage.removeBookingState();
			return defaultState;

		default:
			return state;
	}
}

export type BookingAction =
	| { type: 'SET_SEARCH_PARAMS'; payload: Partial<BookingState['searchParams']> }
	| { type: 'SET_SEARCH_RESULTS'; payload: { trips: Trip[]; isLoading: boolean; error: string | null } }
	| { type: 'SELECT_TRIP'; payload: { trip: Trip; initialPaseengerInfo?: Partial<PassengerInfo>[] } }
	| { type: 'CLEAR_SELECTION' }
	| { type: 'SET_STEP'; payload: BookingState['currentStep'] }
	| { type: 'UPDATE_PASSENGER'; payload: { index: number; passenger: PassengerInfo } }
	| { type: 'UPDATE_SEAT_ASSIGNMENT'; payload: { seatId: number; passengerId?: string } }
	| { type: 'SET_PAYMENT_METHOD'; payload: string }
	| {
			type: 'SET_BOOKING_DETAILS';
			payload: { bookingId: number; subtotal: number; discountTotal: number; finalTotal: number };
	  }
	| { type: 'SET_PAYMENT_REF'; payload: string | null }
	| {
			type: 'SET_PROMOTION_DETAILS';
			payload: { code: string; discountText: string; discountValue: string };
	  }
	| { type: 'RESTORE_STATE'; payload: Partial<BookingState> }
	| { type: 'RESET_BOOKING' };

export const BookingProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
	// Todo: fixme
	// potential race condition when multiple tabs are opening
	// solution? -> cross-tab syncing?
	// inside useBookingEffects maybe listen to storaging event?
	const [state, dispatch] = useReducer(bookingReducer, null, () => ({
		...defaultState,
		...storage.getBookingState(),
	}));
	const { performSearch } = useBookingEffects({ state, dispatch });

	const updateSearchParams = (params: Partial<BookingState['searchParams']>) => {
		dispatch({ type: 'SET_SEARCH_PARAMS', payload: params });
	};

	const selectTrip = (trip: Trip, initialPaseengerInfo?: Partial<PassengerInfo>[]) => {
		dispatch({ type: 'SELECT_TRIP', payload: { trip, initialPaseengerInfo } });
	};

	const resetBooking = () => {
		dispatch({ type: 'RESET_BOOKING' });
	};

	const manualSearch = async () => {
		await performSearch();
	};

	return (
		<BookingContext.Provider
			value={{
				state,
				dispatch,
				updateSearchParams,
				selectTrip,
				resetBooking,
				manualSearch,
			}}
		>
			{children}
		</BookingContext.Provider>
	);
};
