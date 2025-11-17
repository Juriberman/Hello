import {
	Avatar,
	Button,
	Card,
	Col,
	List,
	Progress,
	Row,
	Space,
	Statistic,
	Table,
	type TableColumnsType,
	Tag,
	Typography,
	theme,
} from 'antd';
import React, { useState } from 'react';
import {
	Bar,
	BarChart,
	CartesianGrid,
	Cell,
	Legend,
	Pie,
	PieChart,
	ResponsiveContainer,
	Tooltip,
	XAxis,
	YAxis,
} from 'recharts';

const { Paragraph, Title, Text } = Typography;

type RouteData = {
	route: string;
	bookings: number;
	revenue: number;
	percentage: number;
	color: string;
};

const routeDatas: RouteData[] = [
	{
		route: 'New York → Boston',
		bookings: 1250,
		revenue: 87500,
		percentage: 28.5,
		color: '#1E40AF',
	},
	{
		route: 'Los Angeles → San Francisco',
		bookings: 980,
		revenue: 68600,
		percentage: 22.3,
		color: '#10B981',
	},
	{
		route: 'Chicago → Detroit',
		bookings: 750,
		revenue: 52500,
		percentage: 17.1,
		color: '#F59E0B',
	},
	{
		route: 'Miami → Orlando',
		bookings: 620,
		revenue: 43400,
		percentage: 14.1,
		color: '#EF4444',
	},
	{
		route: 'Seattle → Portland',
		bookings: 480,
		revenue: 33600,
		percentage: 10.9,
		color: '#8B5CF6',
	},
	{
		route: 'Dallas → Houston',
		bookings: 320,
		revenue: 22400,
		percentage: 7.3,
		color: '#06B6D4',
	},
];

const columns: TableColumnsType<RouteData> = [
	{
		title: 'route',
		dataIndex: 'route',
		render: (d, e) => (
			<>
				<Tag color={e?.color} style={{ margin: 0, padding: '0 8px', fontSize: 10 }} /> {d}
			</>
		),
	},
	{
		title: 'booking',
		dataIndex: 'bookings',
		render: (d) => `${d?.toLocaleString()}`,
	},
	{
		title: 'revenue',
		dataIndex: 'revenue',
		render: (d) => `฿${d?.toLocaleString()}`,
	},
	{
		title: 'share',
		dataIndex: 'percentage',
		render: (d) => `${d}%`,
	},
];

type RouteDataPayload = {
	color: string;
	name: string;
	value: number;
	payload: RouteData;
	dataKey: string;
};

const CustomTooltip: React.FC<{ active?: boolean; payload?: RouteDataPayload[] }> = ({
	active,
	payload,
}) => {
	if (!active || !payload || !payload?.length) {
		return null;
	}

	const data = payload?.[0]?.payload;

	return (
		<Card size="small" style={{ boxShadow: '0 2px 8px rgba(0,0,0,0.15)' }}>
			<Space direction="vertical" size={4}>
				<Text strong>{data?.route}</Text>
				<Text type="secondary" style={{ fontSize: 12 }}>
					Bookings: <Text strong>{data?.bookings?.toLocaleString()}</Text>
				</Text>
				<Text type="secondary" style={{ fontSize: 12 }}>
					Revenue: <Text strong>${data?.revenue?.toLocaleString()}</Text>
				</Text>
				<Text type="secondary" style={{ fontSize: 12 }}>
					Share: <Text strong>{data?.percentage}%</Text>
				</Text>
			</Space>
		</Card>
	);
};

const CustomLegend: React.FC<{
	payload?: RouteDataPayload[];
}> = ({ payload }) => {
	return (
		<Row justify="center" gutter={[16, 8]} style={{ marginTop: 16 }}>
			{payload?.map((entry, index) => (
				<Col key={index}>
					<Space size={6}>
						<Tag color={entry?.color} style={{ margin: 0, padding: '0 8px', fontSize: 10 }} />
						<Text type="secondary" style={{ fontSize: 12 }}>
							{entry?.payload?.route}
						</Text>
					</Space>
				</Col>
			))}
		</Row>
	);
};

const TopPerformers: React.FC<{ routeData: RouteData[] }> = ({ routeData }) => {
	return (
		<div>
			<Title level={5}>Top Performers</Title>
			<List
				itemLayout="horizontal"
				dataSource={routeData?.slice(0, 3)}
				renderItem={(route, index) => (
					<List.Item>
						<List.Item.Meta
							avatar={
								<Avatar size={24} style={{ backgroundColor: '#f0f0f0', color: '#555', fontSize: 12 }}>
									{index + 1}
								</Avatar>
							}
							title={
								<Text strong ellipsis style={{ maxWidth: 150 }}>
									{route?.route}
								</Text>
							}
							description={
								<div style={{ display: 'flex', alignItems: 'center', gap: 8, marginTop: 4 }}>
									<Progress
										percent={route?.percentage}
										size="small"
										showInfo={false}
										strokeColor={route?.color}
										style={{ flex: 1 }}
									/>
									<Text type="secondary" style={{ fontSize: 12 }}>
										{route?.percentage}%
									</Text>
								</div>
							}
						/>
					</List.Item>
				)}
			/>
		</div>
	);
};

const PopularRoutesChart = () => {
	const { token } = theme.useToken();
	const [chartView, setChartView] = useState('pie');

	const totalBookings = routeDatas?.reduce((sum, route) => sum + route?.bookings, 0);
	const totalRevenue = routeDatas?.reduce((sum, route) => sum + route?.revenue, 0);

	return (
		<Card>
			<Title level={4} style={{ margin: 0 }}>
				Popular Routes
			</Title>
			<Paragraph style={{ color: token.colorTextSecondary }}>
				Route performance and booking distribution
			</Paragraph>

			<div style={{ display: 'flex' }}>
				<Space style={{ marginLeft: 'auto' }}>
					<Button
						color="blue"
						variant={chartView === 'pie' ? 'solid' : 'filled'}
						onClick={() => setChartView('pie')}
					>
						Pie
					</Button>
					<Button
						color="blue"
						variant={chartView === 'bar' ? 'solid' : 'filled'}
						onClick={() => setChartView('bar')}
					>
						Bar
					</Button>
				</Space>
			</div>

			<Row>
				<Col span={16}>
					<div style={{ height: 400 }} aria-label="Popular Routes Chart">
						<ResponsiveContainer width="100%" height="100%">
							{chartView === 'pie' ? (
								<PieChart>
									<Pie
										data={routeDatas}
										cx="50%"
										cy="50%"
										outerRadius={140}
										innerRadius={60}
										paddingAngle={2}
										dataKey="bookings"
									>
										{routeDatas?.map((entry, index) => (
											<Cell key={`cell-${index}`} fill={entry?.color} />
										))}
									</Pie>
									<Tooltip content={<CustomTooltip />} />
									<Legend content={<CustomLegend />} />
								</PieChart>
							) : (
								<BarChart data={routeDatas} margin={{ top: 20, right: 30, left: 20, bottom: 5 }}>
									<CartesianGrid strokeDasharray="3 3" stroke={token.colorBorder} />
									<XAxis
										dataKey="route"
										stroke={token.colorTextTertiary}
										fontSize={10}
										angle={-45}
										textAnchor="end"
										height={80}
									/>
									<YAxis stroke={token.colorTextTertiary} fontSize={12} />
									<Tooltip content={<CustomTooltip />} />
									<Bar dataKey="bookings" radius={[4, 4, 0, 0]}>
										{routeDatas?.map((entry, index) => (
											<Cell key={`cell-${index}`} fill={entry?.color} />
										))}
									</Bar>
								</BarChart>
							)}
						</ResponsiveContainer>
					</div>
				</Col>

				<Col>
					<Statistic title="Total Bookings" value={totalBookings?.toLocaleString()} />
					<Statistic title="Total Revenue" value={totalRevenue?.toLocaleString()} />
					<TopPerformers routeData={routeDatas} />
				</Col>
			</Row>

			<Table size="small" pagination={false} columns={columns} dataSource={routeDatas}></Table>
		</Card>
	);
};

export default PopularRoutesChart;
