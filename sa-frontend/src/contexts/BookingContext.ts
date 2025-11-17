import React, { createContext } from 'react';

import type { BookingAction } from '@/providers/BookingProvider';
import type { Trip } from '@/types';
import type { BookingState, PassengerInfo } from '@/types/booking';

export interface BookingContextType {
	state: BookingState;
	dispatch: React.Dispatch<BookingAction>;

	// helper functions
	// all these do are wrapping the dispatch()
	updateSearchParams: (params: Partial<BookingState['searchParams']>) => void;
	selectTrip: (trip: Trip, initialPaseengerInfo?: Partial<PassengerInfo>[]) => void;
	resetBooking: () => void;
	manualSearch: () => Promise<void>;
}

export const BookingContext = createContext<BookingContextType | undefined>(undefined);
