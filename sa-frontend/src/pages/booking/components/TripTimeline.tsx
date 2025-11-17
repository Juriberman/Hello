import { ClockCircleOutlined, EnvironmentOutlined } from '@ant-design/icons';
import { Timeline, Typography, theme } from 'antd';
import dayjs from 'dayjs';

import type { Trip } from '@/types';

import './trip-timeline.css';

const { Text } = Typography;

const formatTime = (timestamp: string) => {
	return dayjs(timestamp).format('HH:mm');
};

type Props = {
	trip: Trip;
};

const TripTimeline: React.FC<Props> = ({ trip }) => {
	const { token } = theme.useToken();

	return (
		<Timeline
			className="trip-timeline"
			items={[
				{
					dot: <ClockCircleOutlined style={{ color: token.colorPrimary }} />,
					children: (
						<div>
							<Text strong style={{ color: token.colorPrimary, fontSize: '1.1em' }}>
								{formatTime(trip.departure_timestamp)}
							</Text>
							<br />
							<Text>{trip.route.origin.name}</Text>
							<br />
							<Text type="secondary" style={{ fontSize: '0.9em' }}>
								{trip.route.origin.province}
							</Text>
						</div>
					),
				},
				{
					dot: <EnvironmentOutlined style={{ color: token.colorSuccess }} />,
					children: (
						<div>
							<Text>{trip.route.destination.name}</Text>
							<br />
							<Text type="secondary" style={{ fontSize: '0.9em' }}>
								{trip.route.destination.province}
							</Text>
						</div>
					),
				},
			]}
		/>
	);
};

export default TripTimeline;
