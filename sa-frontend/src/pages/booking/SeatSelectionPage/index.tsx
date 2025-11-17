import { Button, Card, Col, Row, Space, Typography } from 'antd';
import { useEffect, useState } from 'react';

import { useBooking } from '@/hooks/useBooking';
import { useBookingNavigation } from '@/hooks/useBookingNavigation';
import { bookingService } from '@/services/bookingService';
import type { Booking, DraftBookingPayload } from '@/types';

import BusLayoutVisualization from './components/BusLayoutVisualization';
import PassengerAssigment from './components/PassengerAssigment';
import PriceSummary from './components/PriceSummary';
import { useSeatLayout } from './hooks/useSeatLayout';

const { Title, Text } = Typography;

type BookingStatus = 'idle' | 'processing' | 'success' | 'failed';

const SeatSelectionPage: React.FC = () => {
	const { state: bookingState, dispatch } = useBooking();
	const { goToSearchStep, goToPaymentStep } = useBookingNavigation();

	const [selectedSeats, setSelectedSeats] = useState<number[]>(() =>
		Object.keys(bookingState.seatAssignments).map(Number),
	);

	const [bookingStatus, setBookingStatus] = useState<BookingStatus>('idle');
	// todo: handle error
	const [, setError] = useState<string | null>(null);

	const {
		seatLayout,
		seatSlotById,
		loading: seatLayoutLoading,
		error: seatLayoutError,
	} = useSeatLayout(bookingState?.selectedTrip?.id);

	// ensure selectedTrip
	useEffect(() => {
		if (!bookingState.selectedTrip) {
			goToSearchStep();
		}
	}, [goToSearchStep, bookingState.selectedTrip]);

	if (!bookingState.selectedTrip) {
		return;
	}

	if (seatLayoutLoading) {
		return <>กรุณารอสักครู่</>;
	}

	if (!seatLayout) {
		return <>{seatLayoutError}</>;
	}

	const handleBookingSuccess = (booking: Booking) => {
		setBookingStatus('success');
		setError(null);
		dispatch({
			type: 'SET_BOOKING_DETAILS',
			payload: {
				bookingId: booking.id,
				discountTotal: booking.discount_total,
				finalTotal: booking.final_total,
				subtotal: booking.subtotal,
			},
		});
		goToPaymentStep();
	};

	// failure handler
	const handleBookingFailure = (errorMessage: string) => {
		setBookingStatus('failed');
		setError(errorMessage);
	};

	const handleProcessToPayment = async () => {
		if (!bookingState.selectedTrip || bookingStatus === 'processing') return;

		try {
			setBookingStatus('processing');
			setError(null);

			const findSeatId = (passengerId: string) =>
				Number(Object.entries(bookingState.seatAssignments).find(([, v]) => v === passengerId)?.[0] || '0');

			const payload: DraftBookingPayload = {
				trip_id: bookingState.selectedTrip.id,
				passengers: bookingState.passengers.map((passenger) => ({
					citizen_id: passenger.citizenID,
					name: passenger.name,
					seat_id: findSeatId(passenger.id),
				})),
			};

			const booking = await bookingService.draftBooking(payload);
			handleBookingSuccess(booking);

			// status will be updated via websocket
		} catch (error) {
			console.error('Booking failed:', error);
			const errorMessage = error instanceof Error ? error.message : 'เกิดข้อผิดพลาดในการจองตั่ว';
			handleBookingFailure(errorMessage);
		}
	};

	const handleAssignmentChange = (seatId: number, passengerId: string) => {
		dispatch({ type: 'UPDATE_SEAT_ASSIGNMENT', payload: { seatId, passengerId } });
	};

	const handleToggleSeat = (seatId: number) => {
		dispatch({ type: 'UPDATE_SEAT_ASSIGNMENT', payload: { seatId } });

		const newSelection = selectedSeats.includes(seatId)
			? selectedSeats.filter((s) => s !== seatId)
			: [...selectedSeats, seatId];
		if (newSelection.length <= bookingState.searchParams.passengers) {
			setSelectedSeats(newSelection);
		}
	};

	return (
		<Row gutter={[16, 16]}>
			<Col xs={24} md={14}>
				<div>
					<Title level={2} style={{ margin: 0 }}>
						เลือกที่นั่งของคุณ
					</Title>
					<Text> เลือกที่นั่งที่คุณต้องการสำหรับผู้โดยสาร {bookingState.searchParams.passengers} คน </Text>
				</div>
			</Col>

			<Col xs={24} md={14}>
				<Card style={{ marginBottom: 16 }}>
					<Title level={5} style={{ margin: '0 0 16px 0' }}>
						คำอธิบายสัญลักษณ์
					</Title>

					<Space>
						<Button style={{ width: 48, height: 48 }} variant="filled" color="blue">
							ว่าง
						</Button>
						<Button disabled style={{ width: 48, height: 48 }} variant="filled" color="blue">
							ไม่ว่าง
						</Button>
						<Button style={{ width: 48, height: 48 }} variant="solid" color="green">
							เลือก
						</Button>
					</Space>
				</Card>

				<Card style={{ marginBottom: 16 }}>
					<BusLayoutVisualization
						seatLayout={seatLayout}
						selectedSeats={selectedSeats}
						onToggleSeat={handleToggleSeat}
					/>
				</Card>

				<Card>
					<PassengerAssigment
						seatSlotById={seatSlotById}
						selectedSeats={selectedSeats}
						passengers={bookingState.passengers}
						seatAssignments={bookingState.seatAssignments}
						onProcessToPayment={handleProcessToPayment}
						onAssignmentChange={handleAssignmentChange}
					/>
				</Card>
			</Col>

			<Col xs={24} md={10}>
				<PriceSummary
					trip={bookingState.selectedTrip}
					subtotal={bookingState.subtotal}
					discountTotal={bookingState.discountTotal}
					finalTotal={bookingState.finalTotal}
					seats={selectedSeats.map((seatId) => {
						const assignedPassengerId = bookingState.seatAssignments?.[seatId];
						const assignedPassengerName = bookingState.passengers.find(
							(e) => e.id === assignedPassengerId,
						)?.name;
						const seatName = seatSlotById.get(seatId)?.name || '';
						const seatPrice = bookingState.selectedTrip?.base_price || 0;
						return { seatName, seatPrice, passengerName: assignedPassengerName };
					})}
				/>
			</Col>
		</Row>
	);
};

export default SeatSelectionPage;
