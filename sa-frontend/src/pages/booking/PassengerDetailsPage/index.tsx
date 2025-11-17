import { Button, Card, Col, Row, Typography } from 'antd';
import { useEffect } from 'react';

import { useBooking } from '@/hooks/useBooking';
import { useBookingNavigation } from '@/hooks/useBookingNavigation';
import type { PassengerInfo } from '@/types';

import PassengerDetailsForm from './components/PassengerDetailsForm';
import PriceSummary from './components/PriceSummary';

const { Title, Text } = Typography;

const PassengerDetails: React.FC = () => {
	const { state: bookingState, dispatch } = useBooking();
	const { goToSearchStep, goToSeatStep } = useBookingNavigation();

	const updatedPassenger = (index: number, passenger: PassengerInfo) => {
		dispatch({ type: 'UPDATE_PASSENGER', payload: { index, passenger } });
	};

	// ensure selectedTrip
	useEffect(() => {
		if (!bookingState.selectedTrip) {
			goToSearchStep();
		}
	}, [goToSearchStep, bookingState.selectedTrip]);

	if (!bookingState.selectedTrip) {
		return;
	}

	const canGoNext = bookingState.passengers.every((p) => p.citizenID !== '' && p.name !== '');

	return (
		<Row gutter={[16, 16]} style={{ marginTop: 16 }}>
			<Col xs={24} md={14}>
				<div>
					<Title level={2} style={{ margin: 0 }}>
						ข้อมูลผู้โดยสาร
					</Title>
					<Text> กรอกข้อมูลผู้โดยสาร {bookingState.searchParams.passengers} คน </Text>
				</div>
			</Col>

			<Col xs={24} md={14}>
				<Card>
					{bookingState.passengers.map((passenger, i) => (
						<PassengerDetailsForm
							key={i}
							passenger={passenger}
							onChange={(updated) => updatedPassenger(i, updated)}
						/>
					))}

					<Button type="primary" style={{ width: '100%' }} onClick={goToSeatStep} disabled={!canGoNext}>
						ถัดไป
					</Button>
				</Card>
			</Col>

			<Col xs={24} md={10}>
				<PriceSummary
					trip={bookingState.selectedTrip}
					subtotal={bookingState.subtotal}
					discountTotal={bookingState.discountTotal}
					finalTotal={bookingState.finalTotal}
				/>
			</Col>
		</Row>
	);
};

export default PassengerDetails;
