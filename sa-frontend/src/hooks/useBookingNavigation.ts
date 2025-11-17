import { useCallback, useMemo } from 'react';
import { useNavigate } from 'react-router';

import { STEP_ROUTES } from '@/providers/BookingProvider';
import { type BookingState, bookingStepOrder } from '@/types';

import { useBooking } from './useBooking';

export function useBookingNavigation() {
	const navigate = useNavigate();
	const { state, dispatch } = useBooking();

	const goToStep = useCallback(
		(step: BookingState['currentStep']) => {
			dispatch({ type: 'SET_STEP', payload: step });
			navigate(STEP_ROUTES[step]);
		},
		[dispatch, navigate],
	);

	const goToNextStep = useCallback(() => {
		const currentIndex = bookingStepOrder.indexOf(state.currentStep);
		if (currentIndex < bookingStepOrder.length - 1) {
			const nextStep = bookingStepOrder[currentIndex + 1];
			goToStep(nextStep);
		}
	}, [state.currentStep, goToStep]);

	const goToPreviousStep = useCallback(() => {
		const currentIndex = bookingStepOrder.indexOf(state.currentStep);
		if (currentIndex > 0) {
			const previousStep = bookingStepOrder[currentIndex - 1];
			goToStep(previousStep);
		}
	}, [state.currentStep, goToStep]);

	const goToSearchStep = useCallback(() => goToStep('search'), [goToStep]);
	const goToPassengerStep = useCallback(() => goToStep('passenger-details'), [goToStep]);
	const goToSeatStep = useCallback(() => goToStep('seat-selection'), [goToStep]);
	const goToPaymentStep = useCallback(() => goToStep('payment'), [goToStep]);

	return useMemo(
		() => ({
			currentStep: state.currentStep,
			canGoNext: bookingStepOrder.indexOf(state.currentStep) < bookingStepOrder.length - 1,
			canGoPrevious: bookingStepOrder.indexOf(state.currentStep) > 0,

			goToStep,
			goToNextStep,
			goToPreviousStep,

			goToSearchStep,
			goToPassengerStep,
			goToSeatStep,
			goToPaymentStep,
		}),
		[
			state.currentStep,
			goToStep,
			goToNextStep,
			goToPreviousStep,
			goToSearchStep,
			goToPassengerStep,
			goToSeatStep,
			goToPaymentStep,
		],
	);
}
