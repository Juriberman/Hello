import { Alert, Button, Card, Descriptions, Result, Space, Spin, Typography } from 'antd';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'react-router';

import { ApiClient } from '@/services/apiClient';
import type { ApiResponse } from '@/types';

const { Title, Text } = Typography;

interface PaymentState {
	loading: boolean;
	success: boolean | null;
	error: string | null;
	attempts: number;
}

const INITIAL_STATE: PaymentState = {
	loading: true,
	success: null,
	error: null,
	attempts: 0,
};

const MAX_RETRY_ATTEMPTS = 3;

const triggerPayment = async (
	bookingId: number,
	intent: string,
): Promise<{ success: boolean; error?: string }> => {
	try {
		const result = await ApiClient.getInstance().post<ApiResponse<unknown>>('/api/payment/process', {
			intent,
			booking_id: bookingId,
		});

		return { success: result.success };
	} catch (error) {
		if (error instanceof Error) {
			return { success: false, error: error.message };
		}
		return { success: false, error: 'An unexpected error occurred' };
	}
};

const PaymentTriggerPage: React.FC = () => {
	const hasTriggered = useRef(false);
	const [searchParams] = useSearchParams();
	const [state, setState] = useState<PaymentState>(INITIAL_STATE);

	const bookingId = parseInt(searchParams.get('booking_id') || '');
	const intent = searchParams.get('intent') || 'succeed';
	const isValidBookingId = !isNaN(bookingId) && bookingId > 0;

	const processPayment = useCallback(async () => {
		if (!isValidBookingId) {
			setState((prev) => ({
				...prev,
				loading: false,
				success: false,
				error: 'Invalid booking ID provided',
			}));
			return;
		}

		setState((prev) => ({
			...prev,
			loading: true,
			error: null,
			attempts: prev.attempts + 1,
		}));

		try {
			const result = await triggerPayment(bookingId, intent);
			setState((prev) => ({
				...prev,
				loading: false,
				success: result.success,
				error: result.error || null,
			}));
		} catch (error) {
			setState((prev) => ({
				...prev,
				loading: false,
				success: false,
				error: error instanceof Error ? error.message : 'Payment processing failed',
			}));
		}
	}, [bookingId, intent, isValidBookingId]);

	// Auto-trigger payment on component mount
	useEffect(() => {
		if (hasTriggered.current) return;
		hasTriggered.current = true;
		processPayment();
	}, [processPayment]);

	const handleRetry = () => {
		if (state.attempts >= MAX_RETRY_ATTEMPTS) {
			setState((prev) => ({
				...prev,
				error: `Maximum retry attempts (${MAX_RETRY_ATTEMPTS}) reached. Please contact support.`,
			}));
			return;
		}
		processPayment();
	};

	const renderPaymentDetails = () => (
		<Descriptions column={1} size="small" bordered style={{ marginTop: 16 }}>
			<Descriptions.Item label="Booking ID">
				<Text code={isValidBookingId}>{isValidBookingId ? bookingId : 'Invalid'}</Text>
			</Descriptions.Item>
			<Descriptions.Item label="Payment Intent">
				<Text code>{intent}</Text>
			</Descriptions.Item>
			<Descriptions.Item label="Attempts">
				<Text>{state.attempts}</Text>
			</Descriptions.Item>
		</Descriptions>
	);

	const renderContent = () => {
		if (state.loading) {
			return (
				<div style={{ textAlign: 'center', padding: '40px 0' }}>
					<Spin size="large" tip="Processing payment..." />
					<div style={{ marginTop: 16 }}>
						<Text type="secondary">Please wait while we process your payment...</Text>
					</div>
				</div>
			);
		}

		if (!isValidBookingId) {
			return (
				<Result
					status="warning"
					title="Invalid Payment Request"
					subTitle="The booking ID provided is invalid or missing."
				/>
			);
		}

		if (state.success === true) {
			return (
				<Result
					status="success"
					title="Payment Processed Successfully"
					subTitle={`Your payment for booking #${bookingId} has been completed.`}
				/>
			);
		}

		if (state.success === false) {
			const canRetry = state.attempts < MAX_RETRY_ATTEMPTS;

			return (
				<Space direction="vertical" style={{ width: '100%' }}>
					{state.error && <Alert message="Payment Error" description={state.error} type="error" showIcon />}
					<Result
						status="error"
						title="Payment Processing Failed"
						subTitle={
							canRetry
								? 'The payment could not be processed. You can try again.'
								: 'Maximum retry attempts reached. Please contact support.'
						}
						extra={
							canRetry ? (
								<Button type="primary" onClick={handleRetry}>
									Retry Payment ({state.attempts}/{MAX_RETRY_ATTEMPTS})
								</Button>
							) : (
								<Button type="default" href="/support">
									Contact Support
								</Button>
							)
						}
					/>
				</Space>
			);
		}

		return null;
	};

	return (
		<div
			style={{
				display: 'flex',
				justifyContent: 'center',
				alignItems: 'center',
				minHeight: '100vh',
				padding: '20px',
				backgroundColor: '#f5f5f5',
			}}
		>
			<Card
				style={{
					width: '100%',
					maxWidth: 600,
					boxShadow: '0 4px 12px rgba(0, 0, 0, 0.1)',
				}}
			>
				<div style={{ marginBottom: 24 }}>
					<Title level={3} style={{ marginBottom: 8 }}>
						Mock Payment Gateway
					</Title>
					<Text type="secondary">Simulating webhook for payment testing and validation</Text>
				</div>

				{renderPaymentDetails()}
				{renderContent()}
			</Card>
		</div>
	);
};

export default PaymentTriggerPage;
