import { Button, Card, Flex, Segmented, Space, Typography, theme } from 'antd';
import { useState } from 'react';
import {
	Bar,
	BarChart,
	CartesianGrid,
	Line,
	LineChart,
	ResponsiveContainer,
	Tooltip,
	XAxis,
	YAxis,
} from 'recharts';

const { Paragraph, Title } = Typography;

const chartData: Record<string, object[]> = {
	'7days': [
		{ name: 'Mon', bookings: 45, revenue: 12500 },
		{ name: 'Tue', bookings: 52, revenue: 14200 },
		{ name: 'Wed', bookings: 38, revenue: 10800 },
		{ name: 'Thu', bookings: 61, revenue: 16900 },
		{ name: 'Fri', bookings: 73, revenue: 19800 },
		{ name: 'Sat', bookings: 89, revenue: 24500 },
		{ name: 'Sun', bookings: 67, revenue: 18200 },
	],
	'30days': [
		{ name: 'Week 1', bookings: 320, revenue: 89600 },
		{ name: 'Week 2', bookings: 285, revenue: 79800 },
		{ name: 'Week 3', bookings: 410, revenue: 114800 },
		{ name: 'Week 4', bookings: 378, revenue: 105840 },
	],
	'90days': [
		{ name: 'Month 1', bookings: 1250, revenue: 350000 },
		{ name: 'Month 2', bookings: 1180, revenue: 330400 },
		{ name: 'Month 3', bookings: 1420, revenue: 397600 },
	],
};

const timeRangeOptions = [
	{ value: '7days', label: '7 Days' },
	{ value: '30days', label: '30 Days' },
	{ value: '90days', label: '90 Days' },
];

const BookingTrendsChart = () => {
	const { token } = theme.useToken();
	const [chartType, setChartType] = useState('line');
	const [timeRange, setTimeRange] = useState('7days');

	const currentData = chartData?.[timeRange];

	return (
		<Card style={{ height: '100%' }}>
			<Title level={4} style={{ margin: 0 }}>
				Booking Trends
			</Title>
			<Paragraph style={{ color: token.colorTextSecondary }}>
				Track booking patterns and revenue over time
			</Paragraph>

			<Flex justify="space-between" style={{ marginBottom: 16 }}>
				<Segmented options={timeRangeOptions} onChange={(value) => setTimeRange(value)} />

				<Space>
					<Button
						color="blue"
						variant={chartType === 'line' ? 'solid' : 'filled'}
						onClick={() => setChartType('line')}
					>
						Line
					</Button>
					<Button
						color="blue"
						variant={chartType === 'bar' ? 'solid' : 'filled'}
						onClick={() => setChartType('bar')}
					>
						Bar
					</Button>
				</Space>
			</Flex>

			<div style={{ height: 320 }} aria-label="Booking Trends Chart">
				<ResponsiveContainer width="100%" height="100%">
					{chartType === 'line' ? (
						<LineChart data={currentData}>
							<CartesianGrid strokeDasharray="3 3" stroke={token.colorBorder} />
							<XAxis dataKey="name" stroke={token.colorTextTertiary} fontSize={12} />
							<YAxis stroke={token.colorTextTertiary} fontSize={12} />
							<Tooltip
								contentStyle={{
									backgroundColor: token.colorBgElevated,
									border: `1px solid ${token.colorBorder}`,
									borderRadius: '8px',
									boxShadow: '0 4px 6px -1px rgba(0, 0, 0, 0.1)',
								}}
							/>
							<Line
								type="monotone"
								dataKey="bookings"
								stroke={token.colorPrimary}
								strokeWidth={3}
								dot={{ fill: token.colorPrimary, strokeWidth: 2, r: 4 }}
								activeDot={{ r: 6, stroke: token.colorPrimary, strokeWidth: 2 }}
							/>
						</LineChart>
					) : (
						<BarChart data={currentData}>
							<CartesianGrid strokeDasharray="3 3" stroke={token.colorBorder} />
							<XAxis dataKey="name" stroke={token.colorTextTertiary} fontSize={12} />
							<YAxis stroke={token.colorTextTertiary} fontSize={12} />
							<Tooltip
								contentStyle={{
									backgroundColor: token.colorBgElevated,
									border: `1px solid ${token.colorBorder}`,
									borderRadius: '8px',
									boxShadow: '0 4px 6px -1px rgba(0, 0, 0, 0.1)',
								}}
							/>
							<Bar dataKey="bookings" fill={token.colorPrimary} radius={[4, 4, 0, 0]} />
						</BarChart>
					)}
				</ResponsiveContainer>
			</div>
		</Card>
	);
};

export default BookingTrendsChart;
