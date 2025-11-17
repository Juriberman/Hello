import { Button, type StepProps, Steps } from 'antd';
import React from 'react';
import { Outlet } from 'react-router';

import { useBookingNavigation } from '@/hooks/useBookingNavigation';
import { useRouteStepper } from '@/hooks/useRouteStepper';
import { bookingStepOrder } from '@/types';

const stepItems: StepProps[] = [
	{ title: 'ค้นหา' },
	{ title: 'ผู้โดยสาร' },
	{ title: 'ที่นั้ง' },
	{ title: 'ชำระเงิน' },
];

const BookingLayout: React.FC = () => {
	const { currentStep } = useRouteStepper();
	const { canGoPrevious, goToPreviousStep } = useBookingNavigation();

	const currentStepIndex = bookingStepOrder.indexOf(currentStep) ?? 0;

	return (
		<div style={{ paddingBottom: 16 }}>
			<Steps items={stepItems} current={currentStepIndex} style={{ margin: '24px 0' }} />

			<Outlet />

			{canGoPrevious && (
				<Button variant="outlined" style={{ marginTop: 16 }} onClick={goToPreviousStep}>
					กลับ
				</Button>
			)}
		</div>
	);
};

export default BookingLayout;
