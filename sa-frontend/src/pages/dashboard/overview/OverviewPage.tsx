import { Card, Col, Row, Statistic } from 'antd';

import BookingTrendsChart from './components/BookingTrendsChart';
import PopularRoutesChart from './components/PopularRoutesChart';

const OverviewPage: React.FC = () => {
	return (
		<>
			<Row gutter={24} style={{ marginBottom: 24 }}>
				<Col span={6}>
					<Card>
						<Statistic title="Daily Bookings" value={32} />
					</Card>
				</Col>

				<Col span={6}>
					<Card>
						<Statistic title="Revenue Today" value={'฿18,420'} />
					</Card>
				</Col>

				<Col span={6}>
					<Card>
						<Statistic title="Active Users" value={304} />
					</Card>
				</Col>

				<Col span={6}>
					<Card>
						<Statistic title="Active Routes" value={23} />
					</Card>
				</Col>
			</Row>

			<Row gutter={16} style={{ marginBottom: 24 }}>
				<Col span={12}>
					<BookingTrendsChart />
				</Col>
				<Col span={12}>
					<PopularRoutesChart />
				</Col>
			</Row>
		</>
	);
};

export default OverviewPage;
