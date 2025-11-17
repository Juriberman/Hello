import { CheckCircleTwoTone, DownOutlined } from '@ant-design/icons';
import { Button, Dropdown, List, Typography } from 'antd';
import dayjs from 'dayjs';
import { useMemo } from 'react';
import { NavLink } from 'react-router';

import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { userService } from '@/services/userService';
import type { Booking } from '@/types';

const { Text } = Typography;

const userBookingFetcher: FetchFunction<Booking[]> = async (_, signal) => {
	const result = await userService.getBookings(signal);
	if (!result.success) {
		throw new Error(result.message);
	}
	return { data: result.data, total: 1 };
};

const BookingTab = () => {
	const { data } = useGenericData(userBookingFetcher);

	const bookings = useMemo(
		() =>
			data?.map((e) => ({
				id: e.id,
				from: e.trip?.route.origin.name,
				to: e.trip?.route.destination.name,
				date: dayjs(e.trip?.departure_timestamp).format('YYYY-MM-DD'),
				status: e.status,
			})),
		[data],
	);

	return (
		<List
			itemLayout="horizontal"
			dataSource={bookings}
			renderItem={(item) => (
				<List.Item
					actions={[
						<Dropdown
							menu={{
								items: [
									...(item.status === 'CONFIRMED'
										? [
												{
													key: 1,
													label: (
														<NavLink to={`/booking/confirmation?booking_id=${item.id}`}>ดูตั๋ว</NavLink>
													),
												},
											]
										: []),
									{ key: 2, label: 'ยกเลิกการจอง' },
									{ key: 3, type: 'divider' },
									{ key: 4, label: 'ติดต่อฝ่ายสนับสนุน' },
								],
							}}
							trigger={['click']}
						>
							<Button type="link">
								จัดการ <DownOutlined />
							</Button>
						</Dropdown>,
					]}
				>
					<List.Item.Meta title={`${item.from} → ${item.to}`} description={`วันออกเดินทาง: ${item.date}`} />
					<div>
						{item.status === 'CONFIRMED' ? (
							<CheckCircleTwoTone twoToneColor="#52c41a" />
						) : (
							<Text type="warning">{item.status}</Text>
						)}
					</div>
				</List.Item>
			)}
		/>
	);
};

export default BookingTab;
