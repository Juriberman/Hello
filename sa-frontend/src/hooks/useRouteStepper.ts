import { useEffect } from 'react';
import { useLocation } from 'react-router';

import { ROUTE_STEPS } from '@/providers/BookingProvider';

import { useBooking } from './useBooking';

export const useRouteStepper = () => {
	const location = useLocation();
	const { state, dispatch } = useBooking();

	// sync state with current route
	useEffect(() => {
		const currentStep = ROUTE_STEPS[location.pathname];
		if (currentStep && currentStep !== state.currentStep) {
			dispatch({ type: 'SET_STEP', payload: currentStep });
		}
	}, [location.pathname, state.currentStep, dispatch]);

	return {
		currentStep: ROUTE_STEPS[location.pathname] || 'search',
	};
};
