// components/PaymentProcessingModal.tsx
import { CheckCircleOutlined, CloseCircleOutlined, LoadingOutlined } from '@ant-design/icons';
import { Button, Modal, Result, Spin, Typography, theme } from 'antd';

const { Text } = Typography;

type BookingStatus = 'idle' | 'processing' | 'success' | 'failed';

interface PaymentProcessingModalProps {
	open: boolean;
	status: BookingStatus;
	error?: string | null;
	onReset?: () => void;
	isWebSocketConnected?: boolean;
	children?: React.ReactNode;
}

export const PaymentProcessingModal: React.FC<PaymentProcessingModalProps> = ({
	open,
	status,
	error,
	onReset,
	isWebSocketConnected = false,
	children,
}) => {
	const { token } = theme.useToken();
	const renderContent = () => {
		switch (status) {
			case 'processing':
				return (
					<Result
						icon={
							<Spin
								indicator={<LoadingOutlined style={{ fontSize: 64, color: token.colorPrimary }} />}
								size="large"
							/>
						}
						title="กำลังประมวลผลการจอง"
						subTitle="โปรดรอสักครู่ อย่าปิดหน้าต่างนี้"
						extra={
							<div style={{ textAlign: 'center' }}>
								{children}
								{!isWebSocketConnected && (
									<div style={{ marginTop: 16 }}>
										<Text type="warning" style={{ fontSize: '12px' }}>
											⚠️ การเชื่อมต่อไม่เสถียร กำลังเชื่อมต่อใหม่...
										</Text>
									</div>
								)}
							</div>
						}
					/>
				);

			case 'success':
				return (
					<Result
						icon={<CheckCircleOutlined style={{ color: token.colorSuccess }} />}
						title="จองตั๋วสำเร็จ!"
						subTitle="การจองของคุณได้รับการยืนยันแล้ว กำลังนำทางไปยังหน้าแสดงรายละเอียดการจอง..."
						extra={
							<div style={{ textAlign: 'center' }}>
								<div style={{ marginBottom: 16 }}>
									<Spin size="small" /> <Text>กำลังนำทาง...</Text>
								</div>
							</div>
						}
					/>
				);

			case 'failed':
				return (
					<Result
						icon={<CloseCircleOutlined style={{ color: token.colorError }} />}
						title="การจองล้มเหลว"
						subTitle={error || 'เกิดข้อผิดพลาดในระบบ โปรดลองอีกครั้ง'}
						extra={[
							<Button key="reset" onClick={onReset}>
								เริ่มต้นใหม่
							</Button>,
						]}
					>
						<div style={{ marginTop: 16 }}>
							<Text type="secondary" style={{ fontSize: '14px' }}>
								หากปัญหายังคงอยู่ กรุณาติดต่อเจ้าหน้าที่
							</Text>
						</div>
					</Result>
				);

			default:
				return null;
		}
	};

	// don't show modal for idle state
	if (status === 'idle') return null;

	return (
		<Modal
			title={null}
			open={open}
			closable={status !== 'processing'}
			footer={null}
			centered
			maskClosable={false}
			width={480}
			styles={{
				body: { padding: 0 },
			}}
		>
			{renderContent()}
		</Modal>
	);
};
