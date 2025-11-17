import { CalculatorOutlined, EnvironmentOutlined, GiftOutlined } from '@ant-design/icons';
import { Button, Card, Divider, Flex, Space, Tag, Typography, theme } from 'antd';

import type { Trip } from '@/types';

import TripTimeline from '../../components/TripTimeline';

const { Title, Text } = Typography;

type Props = {
	trip: Trip;
	finalTotal: number;
	subtotal: number;
	discountTotal: number;
	seats?: { seatName: string; seatPrice: number; passengerName?: string }[];
};

const PriceSummary: React.FC<Props> = ({ trip, subtotal, discountTotal, finalTotal, seats }) => {
	const { token } = theme.useToken();

	const formatCurrency = (amount: number) => {
		return new Intl.NumberFormat('th-TH', {
			style: 'currency',
			currency: 'THB',
			minimumFractionDigits: 0,
			maximumFractionDigits: 0,
		}).format(amount);
	};

	const discountPercentage = subtotal > 0 ? Math.round((discountTotal / subtotal) * 100) : 0;
	const hasDiscount = discountTotal > 0;

	return (
		<Card>
			<Title level={5} style={{ margin: ' 0 0 16px 0' }}>
				สรุปราคา
			</Title>

			<TripTimeline trip={trip} />

			<Divider style={{ margin: '16px 0' }} />

			<Title level={5} style={{ marginBottom: 16 }}>
				<EnvironmentOutlined /> ที่นั้งที่ถูกเลือก ({seats?.length})
			</Title>

			{(seats || []).map(({ seatName, seatPrice, passengerName }) => {
				return (
					<Flex align="center" style={{ marginBottom: 8 }} key={seatName}>
						<Button style={{ width: 32, height: 32 }} variant="filled" color="green">
							{seatName}
						</Button>
						<Text
							style={{ marginLeft: 16, color: passengerName ? '' : token.colorWarning, fontWeight: 400 }}
						>
							{passengerName || 'เลือกผู้โดยสาร'}
						</Text>
						<Text style={{ marginLeft: 'auto' }}>{seatPrice}฿</Text>
					</Flex>
				);
			})}

			<Divider style={{ margin: '16px 0' }} />

			<Space direction="vertical" style={{ width: '100%' }} size="small">
				<Flex justify="space-between" align="center">
					<Space>
						<CalculatorOutlined style={{ color: token.colorTextSecondary }} />
						<Text>ราคาย่อย</Text>
					</Space>
					<Text>{formatCurrency(subtotal)}</Text>
				</Flex>

				{hasDiscount && (
					<Flex justify="space-between" align="center">
						<Space>
							<GiftOutlined style={{ color: token.colorSuccess }} />
							<Text>ส่วนลด</Text>
							{discountPercentage > 0 && <Tag color="green">-{discountPercentage}%</Tag>}
						</Space>
						<Text style={{ color: token.colorSuccess }}>-{formatCurrency(discountTotal)}</Text>
					</Flex>
				)}

				{hasDiscount && (
					<Flex justify="space-between" align="center" style={{ opacity: 0.7 }}>
						<Text type="secondary" style={{ fontSize: '12px' }}>
							{formatCurrency(subtotal)} - {formatCurrency(discountTotal)}
						</Text>
					</Flex>
				)}
			</Space>

			<Divider style={{ margin: '12px 0' }} />

			<Flex justify="space-between" align="center">
				<Text strong style={{ fontSize: '16px' }}>
					ทั้งหมด
				</Text>
				<Text
					strong
					style={{
						color: token.colorPrimary,
						fontSize: '18px',
						fontWeight: 700,
					}}
				>
					{formatCurrency(finalTotal)}
				</Text>
			</Flex>

			{/* Show savings if there's a discount */}
			{hasDiscount && (
				<Flex justify="center" style={{ marginTop: '8px' }}>
					<Text
						type="success"
						style={{
							fontSize: '12px',
							backgroundColor: token.colorSuccessBg,
							padding: '2px 8px',
							borderRadius: '4px',
							border: `1px solid ${token.colorSuccessBorder}`,
						}}
					>
						🎉 คุณประหยัดได้ {formatCurrency(discountTotal)}!
					</Text>
				</Flex>
			)}
		</Card>
	);
};

export default PriceSummary;
