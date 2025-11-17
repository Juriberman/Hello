import { CheckCircleOutlined } from '@ant-design/icons';
import { Button, Card, Skeleton, Space, Statistic, Typography, theme } from 'antd';
import dayjs from 'dayjs';
import { useEffect, useMemo } from 'react';
import { useNavigate, useSearchParams } from 'react-router';

import { useAuth } from '@/hooks/useAuth';
import { useBooking } from '@/hooks/useBooking';
import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { bookingService } from '@/services/bookingService';
import type { BookingSummary } from '@/types';

import TripSummary from './components/TripSummary';

const { Title, Paragraph } = Typography;

const makeBookingFetcher = (bookingId: string | null): FetchFunction<BookingSummary> => {
	if (!bookingId) {
		return async () => {
			throw new Error('No booking ID provided');
		};
	}

	const id = Number(bookingId);
	if (isNaN(id)) {
		return async () => {
			throw new Error('Invalid booking ID format');
		};
	}

	return async (_, signal) => {
		const result = await bookingService.getBookingSummary(id, signal);
		if (!result.success) {
			throw new Error(result.message);
		}
		return { data: result.data, total: 1 };
	};
};

const ConfirmPage: React.FC = () => {
	const [searchParams] = useSearchParams();
	const navigate = useNavigate();
	const { token } = theme.useToken();
	const { dispatch } = useBooking();
	const { isAuthenticated } = useAuth();

	const bookingId = searchParams.get('booking_id');
	const bookingFetcher = useMemo(() => makeBookingFetcher(bookingId), [bookingId]);
	const { data: { booking, seats, staffs } = {}, loading, error } = useGenericData(bookingFetcher);

	const driver = staffs?.find((e) => e.role === 'driver');
	const attendant = staffs?.find((e) => e.role === 'attendant');

	useEffect(() => {
		if (booking) {
			dispatch({ type: 'CLEAR_SELECTION' });
		}
	}, [booking, dispatch]);

	const handleNewBooking = () => {
		dispatch({ type: 'RESET_BOOKING' });
		navigate('/booking/search');
	};

	const handleViewBookings = () => {
		navigate('/profile');
	};

	// Loading state
	if (loading) {
		return (
			<main style={{ minHeight: '100vh', backgroundColor: '#f7f7f7' }}>
				<div style={{ maxWidth: 720, marginInline: 'auto', padding: '32px 16px' }}>
					<Skeleton active />
					<div style={{ marginTop: 24 }}>
						<Skeleton active />
					</div>
				</div>
			</main>
		);
	}

	// Error state
	if (error || !booking || !booking.trip) {
		return (
			<main style={{ minHeight: '100vh', backgroundColor: '#f7f7f7' }}>
				<div style={{ maxWidth: 720, marginInline: 'auto', padding: '32px 16px', textAlign: 'center' }}>
					<Card>
						<Title level={3} type="danger">
							ไม่พบข้อมูลการจอง
						</Title>
						<Paragraph>{error || 'ไม่สามารถโหลดข้อมูลการจองได้ กรุณาลองอีกครั้ง'}</Paragraph>
						<Space>
							<Button type="primary" onClick={handleNewBooking}>
								จองตั๋วใหม่
							</Button>
							<Button onClick={handleViewBookings}>ดูการจองทั้งหมด</Button>
						</Space>
					</Card>
				</div>
			</main>
		);
	}

	const departureTime = dayjs(booking.trip.departure_timestamp);
	const isUpcoming = departureTime.isAfter(dayjs());

	return (
		<main style={{ minHeight: '100vh', backgroundColor: '#f7f7f7' }}>
			<div
				style={{
					maxWidth: 720,
					marginInline: 'auto',
					padding: '32px 16px',
					display: 'flex',
					flexDirection: 'column',
					gap: 24,
				}}
			>
				{/* Success Header */}
				<div style={{ textAlign: 'center' }}>
					<CheckCircleOutlined
						style={{
							fontSize: 64,
							color: token.colorSuccess,
							marginBottom: 16,
						}}
					/>
					<Title level={2} style={{ color: token.colorSuccess, marginBottom: 8 }}>
						ยืนยันการจองแล้ว!
					</Title>
					<Paragraph style={{ fontSize: '16px', marginBottom: 0 }}>
						ตั๋วรถบัสของคุณถูกจองเรียบร้อยแล้ว
					</Paragraph>
					<Paragraph type="secondary">
						หมายเลขการจอง: <strong>#{booking.id}</strong>
					</Paragraph>
				</div>

				<TripSummary
					subtotal={booking.subtotal}
					discountTotal={booking.discount_total}
					finalTotal={booking.final_total}
					trip={booking.trip}
					driverName={driver?.staff.name || ''}
					attendantName={attendant?.staff.name || ''}
					seats={seats?.map((e) => ({ seatName: e.seat.name, passengerName: e.passenger?.name }))}
				/>

				{/* Departure Countdown */}
				{isUpcoming && (
					<Card title="เวลาจนถึงเวลาออกเดินทาง">
						<div style={{ textAlign: 'center' }}>
							<Statistic.Timer
								type="countdown"
								value={departureTime.valueOf()}
								format="D วัน H ชั่วโมง m นาที s วินาที"
								style={{ marginBottom: 16 }}
							/>
							<Paragraph style={{ fontSize: '16px', marginBottom: 0 }}>
								{departureTime.format('dddd, D MMMM YYYY เวลา HH:mm น.')}
							</Paragraph>
						</div>
					</Card>
				)}

				{/* Actions */}
				<Card>
					<div style={{ textAlign: 'center' }}>
						<Title level={4}>ขั้นตอนถัดไป</Title>
						<Paragraph type="secondary" style={{ marginBottom: 24 }}>
							อย่าลืมมาที่สถานีก่อนเวลาออกรถอย่างน้อย 15 นาที
						</Paragraph>

						<Space size="large" wrap>
							{isAuthenticated && (
								<Button size="large" onClick={handleViewBookings}>
									{' '}
									ดูการจองทั้งหมด{' '}
								</Button>
							)}
							<Button type="primary" size="large" onClick={handleNewBooking}>
								จองตั๋วใหม่
							</Button>
						</Space>
					</div>
				</Card>
			</div>
		</main>
	);
};

export default ConfirmPage;
