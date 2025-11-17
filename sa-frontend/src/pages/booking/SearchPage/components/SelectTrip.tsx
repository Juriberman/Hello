import { Button, Card, Col, Empty, Flex, Row, Spin, Typography } from 'antd';
import dayjs from 'dayjs';

import type { Trip } from '@/types';

import TripTimeline from '../../components/TripTimeline';

export interface SearchFormData {
	origin: string; // "s:123" or "p:Bangkok"
	destination: string; // "s:456" or "p:Khon Kaen"
	date: string; // YYYY-MM-DD
	passengers: number;
}

const { Text, Title } = Typography;

interface SelectTripProps {
	trips: Trip[];
	isLoading: boolean;
	hasSearched: boolean;
	onTripSelect: (trip: Trip) => void;
	searchFormData: SearchFormData;
}
const formatDate = (dateString: string) => {
	return dayjs(dateString).format('DD MMMM YYYY');
};

const SelectTrip: React.FC<SelectTripProps> = ({
	trips,
	isLoading,
	hasSearched,
	onTripSelect,
	searchFormData,
}) => {
	const getStationName = (stationValue: string, isOrigin = true): string => {
		if (!stationValue || trips.length === 0) {
			return '';
		}

		const [type] = stationValue.split(':');
		const trip = trips[0];

		if (type === 's') {
			const station = isOrigin ? trip.route.origin : trip.route.destination;
			return station.name;
		} else {
			const station = isOrigin ? trip.route.origin : trip.route.destination;
			return station.province;
		}
	};

	const renderSearchSummary = () => {
		if (!hasSearched || trips.length === 0) {
			return null;
		}

		const originName = getStationName(searchFormData.origin, true);
		const destinationName = getStationName(searchFormData.destination, false);
		const formattedDate = formatDate(searchFormData.date);

		return (
			<Card style={{ marginBottom: 16 }} size="small">
				<Title level={5} style={{ margin: '0 0 4px 0' }}>
					{originName} → {destinationName}
				</Title>
				<Text type="secondary">
					{formattedDate} • {searchFormData.passengers} ผู้โดยสาร
				</Text>
			</Card>
		);
	};

	if (isLoading) {
		return (
			<div style={{ textAlign: 'center', padding: '40px 0' }}>
				<Spin size="large" />
				<div style={{ marginTop: 16 }}>
					<Text>กำลังค้นหาเที่ยวรถ...</Text>
				</div>
			</div>
		);
	}

	if (!hasSearched) {
		return <Empty description="กรุณาค้นหาเที่ยวรถที่ต้องการ" image={Empty.PRESENTED_IMAGE_SIMPLE} />;
	}

	if (hasSearched && trips.length === 0) {
		return (
			<div>
				{renderSearchSummary()}
				<Empty description="ไม่พบเที่ยวรถที่ตรงกับเงื่อนไขการค้นหา" image={Empty.PRESENTED_IMAGE_SIMPLE} />
			</div>
		);
	}

	const renderTrip = (trip: Trip) => (
		<Card key={trip.id}>
			<Row align="middle">
				<Col span={14}>
					<TripTimeline trip={trip} />
				</Col>

				<Col span={6}>
					<Flex vertical align="center" gap={8}>
						<Text type="secondary" style={{ fontSize: '0.9em' }}>
							ระยะทาง {trip.route.distance_km} กม.
						</Text>
						<Text type="secondary" style={{ fontSize: '0.9em' }}>
							ระยะเวลา {trip.route.duration_hours} ชั่วโมง
						</Text>
					</Flex>
				</Col>

				<Col span={4}>
					<Flex vertical align="flex-end" gap={12}>
						<div style={{ textAlign: 'right' }}>
							<Text strong style={{ fontSize: '1.5rem' }}>
								฿{trip.base_price.toLocaleString()}
							</Text>{' '}
							<Text type="secondary" style={{ fontSize: '0.9em' }}>
								/ คน
							</Text>
							<br />
							<Text type="success">ที่นั่งคงเหลือ {trip.seat_count} ที่</Text>
						</div>

						<Button
							type="primary"
							size="large"
							onClick={() => onTripSelect(trip)}
							disabled={trip.seat_count < searchFormData.passengers}
							style={{ minWidth: 80 }}
						>
							{trip.seat_count < searchFormData.passengers ? 'เต็ม' : 'เลือก'}
						</Button>
					</Flex>
				</Col>
			</Row>
		</Card>
	);

	return (
		<div style={{ minHeight: 'calc(100vh - 48px)' }}>
			{renderSearchSummary()}

			<Title level={4} style={{ marginBottom: 16 }}>
				พบ {trips.length} เที่ยว
			</Title>

			<Flex vertical gap={16}>
				{trips.map(renderTrip)}
			</Flex>
		</div>
	);
};

export default SelectTrip;
