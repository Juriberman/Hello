import { Button, Card, Col, Collapse, type CollapseProps, QRCode, Row, Typography } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router';

import { useBooking } from '@/hooks/useBooking';
import { useBookingNavigation } from '@/hooks/useBookingNavigation';
import { useBookingWebSocket } from '@/hooks/useBookingWebsocket';
import { bookingService } from '@/services/bookingService';

import PriceSummary from '../PassengerDetailsPage/components/PriceSummary';
import ApplyPromotionForm from './components/ApplyPromotionForm';
import { PaymentProcessingModal } from './components/PaymentProcessingModal';

const { Title, Text, Link } = Typography;

type BookingStatus = 'idle' | 'processing' | 'success' | 'failed';

interface WebSocketMessage {
	type: string;
	error?: string;
}

interface PromotionResult {
	discountText: string;
	discountValue: string;
}

// Constants
const PAYMENT_METHODS: CollapseProps['items'] = [
	{
		key: '1',
		label: 'QR Code',
		children: 'โปรดเตรียมแอพธนาคารของคุณให้พร้อม เพื่อแสกน QR Code ในขั้นตอนต่อไป',
	},
	{
		key: '2',
		label: 'บัตรเครดิต/เดบิต',
	},
	{
		key: '3',
		label: 'เคาน์เตอร์',
	},
];

const SUCCESS_REDIRECT_DELAY = 2000;

const getQRCodeUrl = (paymentRefId?: string | null): string =>
	paymentRefId ? `${window.location.origin}/payment-trigger?booking_id=${paymentRefId}&intent=succeed` : '';

const PaymentPage: React.FC = () => {
	const { state: bookingState, dispatch } = useBooking();
	const { goToSearchStep } = useBookingNavigation();
	const [messageApi, messageContext] = useMessage();
	const navigate = useNavigate();

	const paymentRefId = bookingState.paymentRef || null;
	const [bookingStatus, setBookingStatus] = useState<BookingStatus>(() =>
		paymentRefId ? 'processing' : 'idle',
	);
	const [error, setError] = useState<string | null>(null);
	const [selectedPaymentMethod, setSelectedPaymentMethod] = useState<string[]>(['1']);

	const { isConnected, lastMessage } = useBookingWebSocket(paymentRefId);

	const isProcessing = useMemo(() => bookingStatus === 'processing', [bookingStatus]);
	const showModal = useMemo(() => bookingStatus !== 'idle', [bookingStatus]);
	const qrCodeURL = useMemo(() => getQRCodeUrl(paymentRefId), [paymentRefId]);
	const canProcessPayment = useMemo(
		() => Boolean(bookingState.bookingId && !isProcessing),
		[bookingState.bookingId, isProcessing],
	);

	const handleBookingSuccess = useCallback(() => {
		setBookingStatus('success');
		setError(null);

		setTimeout(() => {
			navigate(`/booking/confirmation?booking_id=${paymentRefId}`);
		}, SUCCESS_REDIRECT_DELAY);
	}, [navigate, paymentRefId]);

	const handleBookingFailure = useCallback((errorMessage: string) => {
		setBookingStatus('failed');
		setError(errorMessage);
	}, []);

	const resetBooking = useCallback(() => {
		setBookingStatus('idle');
		setError(null);
		dispatch({ type: 'SET_PAYMENT_REF', payload: null });
		dispatch({ type: 'CLEAR_SELECTION' });
	}, [dispatch]);

	const handleCompleteBooking = useCallback(async () => {
		if (!canProcessPayment) return;

		const bookingId = bookingState.bookingId!;
		const code = bookingState.promotionCode;

		try {
			setBookingStatus('processing');
			setError(null);

			const result = await bookingService.finalizeBooking(bookingId, {
				promotion_code: code,
			});

			if (!result.success) {
				throw new Error(result.message || 'Failed to create payment');
			}

			dispatch({
				type: 'SET_PAYMENT_REF',
				payload: result.data.id.toString(),
			});

			// Status will be updated via WebSocket
		} catch (error) {
			console.error('Booking failed:', error);
			const errorMessage = error instanceof Error ? error.message : 'เกิดข้อผิดพลาดในการจองตั่ว';
			handleBookingFailure(errorMessage);
		}
	}, [
		canProcessPayment,
		bookingState.bookingId,
		bookingState.promotionCode,
		dispatch,
		handleBookingFailure,
	]);

	const handleApplyPromotion = useCallback(
		async (code: string): Promise<PromotionResult> => {
			if (!canProcessPayment) {
				throw new Error('Cannot apply promotion at this time');
			}

			const bookingId = bookingState.bookingId!;

			try {
				const result = await bookingService.applyPromotionCode(bookingId, code || '-');

				if (!result.success) {
					throw new Error(result.message || 'Failed to apply promotion code');
				}

				const { subtotal, final_total, discount_total, promotion } = result.data;
				const discountText = promotion.name;
				const discountValue =
					promotion.discount_type === 'fixed'
						? `${promotion.discount_value}฿`
						: `${promotion.discount_value}%`;

				dispatch({
					type: 'SET_PROMOTION_DETAILS',
					payload: { code, discountText, discountValue },
				});
				dispatch({
					type: 'SET_BOOKING_DETAILS',
					payload: {
						bookingId,
						discountTotal: discount_total,
						subtotal,
						finalTotal: final_total,
					},
				});

				messageApi.success(result.message || 'Promotion applied successfully');

				return { discountText, discountValue };
			} catch (error) {
				console.error('Failed to apply promotion:', error);
				const errorMessage = error instanceof Error ? error.message : 'ไม่สามารถใช้โปรโมชั่นได้';

				messageApi.error(errorMessage);
				throw error;
			}
		},
		[canProcessPayment, bookingState.bookingId, dispatch, messageApi],
	);

	const handleClearPromotion = useCallback(() => {
		if (!canProcessPayment) return;

		const bookingId = bookingState.bookingId!;

		dispatch({
			type: 'SET_PROMOTION_DETAILS',
			payload: { code: '', discountText: '', discountValue: '' },
		});
		dispatch({
			type: 'SET_BOOKING_DETAILS',
			payload: {
				bookingId,
				discountTotal: 0,
				subtotal: bookingState.subtotal,
				finalTotal: bookingState.subtotal,
			},
		});
	}, [canProcessPayment, bookingState.bookingId, bookingState.subtotal, dispatch]);

	useEffect(() => {
		if (!lastMessage) return;

		console.log('WebSocket message received:', lastMessage);
		const message = lastMessage as WebSocketMessage;

		switch (message.type) {
			case 'booking_confirmed':
				handleBookingSuccess();
				break;
			case 'booking_failed':
				handleBookingFailure(message.error || 'Booking failed');
				break;
			case 'processing':
				// Keep processing state
				break;
			default:
				console.warn('Unknown WebSocket message type:', message.type);
		}
	}, [lastMessage, handleBookingSuccess, handleBookingFailure]);

	useEffect(() => {
		if (!bookingState.selectedTrip) {
			goToSearchStep();
		}
	}, [goToSearchStep, bookingState.selectedTrip]);

	const renderModalContent = () => {
		if (!qrCodeURL) return null;

		return (
			<div style={{ textAlign: 'center', marginTop: 16 }}>
				<QRCode value={qrCodeURL} size={200} style={{ marginInline: 'auto' }} />
				<div style={{ marginTop: 16 }}>
					<Link href={qrCodeURL} target="_blank" rel="noopener noreferrer">
						Open Payment Link
					</Link>
				</div>
			</div>
		);
	};

	if (!bookingState.selectedTrip) {
		return null;
	}

	return (
		<>
			{messageContext}
			<Row gutter={[16, 16]}>
				<Col xs={24} md={14}>
					<div style={{ marginBottom: 24 }}>
						<Title level={2} style={{ margin: 0 }}>
							ดำเนินการจองให้เสร็จสมบูรณ์
						</Title>
						<Text type="secondary">
							ตรวจสอบรายละเอียดการเดินทางและชำระเงินให้เสร็จสิ้นเพื่อยืนยันการจองของคุณ
						</Text>
					</div>

					<Card style={{ marginBottom: 16 }}>
						<ApplyPromotionForm
							discountText={bookingState.discountText}
							discountValue={bookingState.discountValue}
							appliedCode={bookingState.promotionCode}
							onClearCode={handleClearPromotion}
							onApplyCode={handleApplyPromotion}
						/>
					</Card>

					<Card>
						<Title level={4} style={{ marginBottom: 16 }}>
							เลือกวิธีการชำระเงิน
						</Title>

						<Collapse
							activeKey={selectedPaymentMethod}
							onChange={setSelectedPaymentMethod}
							items={PAYMENT_METHODS}
						/>

						<Button
							type="primary"
							size="large"
							block
							style={{ marginTop: 24 }}
							onClick={handleCompleteBooking}
							loading={isProcessing}
							disabled={!canProcessPayment}
						>
							{isProcessing ? 'กำลังดำเนินการ...' : 'ดำเนินการชำระเงิน'}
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

			<PaymentProcessingModal
				open={showModal}
				status={bookingStatus}
				error={error}
				onReset={resetBooking}
				isWebSocketConnected={isConnected}
			>
				{renderModalContent()}
			</PaymentProcessingModal>
		</>
	);
};

export default PaymentPage;
