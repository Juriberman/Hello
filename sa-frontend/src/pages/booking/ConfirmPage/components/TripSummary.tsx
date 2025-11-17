import { CalculatorOutlined, EnvironmentOutlined, GiftOutlined, UserOutlined } from '@ant-design/icons';
import { Card, Col, Divider, Flex, Row, Space, Tag, Typography, theme } from 'antd';
import dayjs from 'dayjs';

import type { Trip } from '@/types';

const { Title, Text } = Typography;

type Props = {
	trip: Trip;
	subtotal: number;
	discountTotal: number;
	finalTotal: number;
	driverName: string;
	attendantName: string;
	seats?: { seatName: string; passengerName?: string }[];
};

const TripSummary: React.FC<Props> = ({
	trip,
	subtotal,
	discountTotal,
	finalTotal,
	driverName,
	attendantName,
	seats,
}) => {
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
			<Title level={4} style={{ margin: '0 0 16px 0', textAlign: 'center' }}>
				<EnvironmentOutlined /> <br /> รายละเอียดการจอง
			</Title>

			<Flex justify="space-between" style={{ marginBottom: 24, position: 'relative' }}>
				<div style={{ textAlign: 'center' }}>
					<Text style={{ color: token.colorTextSecondary }}>จาก</Text>
					<br />
					<Text style={{ fontSize: '1.125em', fontWeight: 500 }}>{trip.route.origin.name}</Text>
					<br />
					<Text style={{ color: token.colorTextSecondary }}>
						{dayjs(trip.departure_timestamp).format('HH:mm')}
					</Text>
				</div>
				<Flex
					align="center"
					style={{ position: 'absolute', left: '50%', height: '100%', transform: 'translateX(-50%)' }}
				>
					<div
						style={{ width: 8, height: 8, backgroundColor: token.colorPrimary, borderRadius: '100%' }}
					></div>
					<svg
						style={{ marginInline: 8 }}
						xmlns="http://www.w3.org/2000/svg"
						width="16"
						height="16"
						viewBox="0 0 24 24"
						fill="none"
						stroke={token.colorPrimary}
						strokeWidth="2"
						strokeLinecap="round"
						strokeLinejoin="round"
					>
						<path stroke="none" d="M0 0h24v24H0z" fill="none" />
						<path d="M6 17m-2 0a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" />
						<path d="M18 17m-2 0a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" />
						<path d="M4 17h-2v-11a1 1 0 0 1 1 -1h14a5 7 0 0 1 5 7v5h-2m-4 0h-8" />
						<path d="M16 5l1.5 7l4.5 0" />
						<path d="M2 10l15 0" />
						<path d="M7 5l0 5" />
						<path d="M12 5l0 5" />
					</svg>
					<div
						style={{ width: 8, height: 8, backgroundColor: token.colorPrimary, borderRadius: '100%' }}
					></div>
				</Flex>
				<div style={{ textAlign: 'center' }}>
					<Text style={{ color: token.colorTextSecondary }}>ถึง</Text>
					<br />
					<Text style={{ fontSize: '1.125em', fontWeight: 500 }}>{trip.route.destination.name}</Text>
					<br />
					<Text style={{ color: token.colorTextSecondary }}>
						{dayjs(trip.departure_timestamp)
							.add(trip.route.distance_km / 60, 'hour')
							.format('HH:mm')}
					</Text>
				</div>
			</Flex>

			<Divider style={{ margin: '16px 0' }} />

			<Row style={{ marginBottom: 16 }}>
				<Col span={12}>
					<Text style={{ color: token.colorTextSecondary }}>คนขับ</Text>
					<br />
					<Text style={{ fontSize: '1.125em', fontWeight: 500 }}>{driverName}</Text>
				</Col>

				<Col span={12}>
					<Text style={{ color: token.colorTextSecondary }}>ผู้ช่วย</Text>
					<br />
					<Text style={{ fontSize: '1.125em', fontWeight: 500 }}>{attendantName}</Text>
				</Col>
			</Row>

			<Row>
				<Col span={12}>
					<Text style={{ color: token.colorTextSecondary }}>ป้ายทะเบียนรถ</Text>
					<br />
					<Text style={{ fontSize: '1.125em', fontWeight: 500 }}>3งจ-9009</Text>
				</Col>

				<Col span={12}>
					<Text style={{ color: token.colorTextSecondary }}>ที่นั้ง</Text>
					<br />
					<Text style={{ fontSize: '1.125em', fontWeight: 500 }}>
						{seats?.map((e) => e.seatName).join(', ')}
					</Text>
				</Col>
			</Row>

			<Divider style={{ margin: '16px 0' }} />

			<Title level={5} style={{ marginBottom: 16 }}>
				ผู้โดยสาร
			</Title>

			{(seats || []).map(({ seatName, passengerName }) => {
				return (
					<Flex align="center" style={{ marginBottom: 8 }} key={seatName}>
						<UserOutlined style={{ color: token.colorPrimary }} />
						<Text style={{ marginLeft: 16, fontWeight: 500 }}>{passengerName}</Text>
						<div style={{ marginLeft: 'auto', textAlign: 'center' }}>
							<Text style={{ color: token.colorTextSecondary }}>ที่นั่ง</Text>
							<br />
							<Text style={{ fontWeight: 500 }}>{seatName}</Text>
						</div>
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

export default TripSummary;
