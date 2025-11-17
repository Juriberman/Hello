import { Button, DatePicker, Form, Select, Space } from 'antd';
import type { Dayjs } from 'dayjs';
import React from 'react';

import { useGenericData } from '@/hooks/useGenericData';
import type { FetchFunction } from '@/hooks/useGenericData';
import { routeService } from '@/services/routeService';
import { vehicleService } from '@/services/vehicleService';

import type { MetaOption } from './trip.table';

const { RangePicker } = DatePicker;

type TripFilterProps = {
	onFilter: (filter: string) => void;
};

type TripSearchParams = {
	route_id?: number;
	vehicle_id?: number;
	status?: string;
	departure_timestamp?: [Dayjs, Dayjs];
	created_at?: [Dayjs, Dayjs];
	updated_at?: [Dayjs, Dayjs];
};

// ================== build filter ==================
function buildTripSearchFilter(params: TripSearchParams): string {
	const { route_id, vehicle_id, status, departure_timestamp, created_at, updated_at } = params;
	const filters: string[] = [];

	if (route_id) filters.push(`route_id = ${route_id}`);
	if (vehicle_id) filters.push(`vehicle_id = ${vehicle_id}`);
	if (status) filters.push(`status = '${status}'`);

	if (departure_timestamp) {
		const [begins, ends] = departure_timestamp;
		filters.push(`departure_timestamp > '${begins.format('YYYY-MM-DD HH:mm:ss')}'`);
		filters.push(`departure_timestamp < '${ends.format('YYYY-MM-DD HH:mm:ss')}'`);
	}

	if (created_at) {
		const [begins, ends] = created_at;
		filters.push(`created_at > '${begins.format('YYYY-MM-DD HH:mm:ss')}'`);
		filters.push(`created_at < '${ends.format('YYYY-MM-DD HH:mm:ss')}'`);
	}

	if (updated_at) {
		const [begins, ends] = updated_at;
		filters.push(`updated_at > '${begins.format('YYYY-MM-DD HH:mm:ss')}'`);
		filters.push(`updated_at < '${ends.format('YYYY-MM-DD HH:mm:ss')}'`);
	}

	return filters.join(' AND ');
}

// ================== meta fetcher ==================
const tripMetaFetcher: FetchFunction<{
	routes: MetaOption[];
	vehicles: MetaOption[];
}> = async (_, signal) => {
	const [routeRes, vehicleRes] = await Promise.all([
		routeService.getRoutes({ pagination: { page: 0, page_size: 100 } }, signal),
		vehicleService.getVehicles({ pagination: { page: 0, page_size: 100 } }, signal),
	]);

	if (signal.aborted) return;

	if (!routeRes.success) throw new Error(routeRes.message);
	if (!vehicleRes.success) throw new Error(vehicleRes.message);

	return {
		data: {
			routes: routeRes.data.records.map((r) => ({
				key: r.id,
				value: r.id,
				label: `${r.origin.name} → ${r.destination.name}`,
			})),
			vehicles: vehicleRes.data.records.map((v) => ({
				key: v.id,
				value: v.id,
				label: v.license_plate,
			})),
		},
		total: 0,
	};
};

// ================== component ==================
const TripFilter: React.FC<TripFilterProps> = ({ onFilter }) => {
	const { data } = useGenericData(tripMetaFetcher);
	const [form] = Form.useForm();

	const handleFinish = (values: TripSearchParams) => {
		const filter = buildTripSearchFilter(values);
		onFilter(filter);
	};

	const handleReset = () => {
		form.resetFields();
		onFilter('');
	};

	return (
		<Form form={form} layout="inline" onFinish={handleFinish} style={{ gap: '8px 0' }}>
			<Form.Item name="route_id">
				<Select placeholder="Select Route" allowClear style={{ width: 220 }} options={data?.routes} />
			</Form.Item>

			<Form.Item name="vehicle_id">
				<Select placeholder="Select Vehicle" allowClear style={{ width: 180 }} options={data?.vehicles} />
			</Form.Item>

			<Form.Item name="status">
				<Select
					placeholder="Select Status"
					allowClear
					style={{ width: 160 }}
					options={[
						{ key: 'scheduled', value: 'scheduled', label: 'Scheduled' },
						{ key: 'in_progress', value: 'in_progress', label: 'In Progress' },
						{ key: 'completed', value: 'completed', label: 'Completed' },
						{ key: 'canceled', value: 'canceled', label: 'Canceled' },
					]}
				/>
			</Form.Item>

			<Form.Item name="departure_timestamp">
				<RangePicker showTime placeholder={['Departure from', 'Departure to']} />
			</Form.Item>

			<Form.Item name="created_at">
				<RangePicker placeholder={['Created from', 'Created to']} />
			</Form.Item>

			<Form.Item name="updated_at">
				<RangePicker placeholder={['Updated from', 'Updated to']} />
			</Form.Item>

			<Form.Item style={{ marginLeft: 'auto' }}>
				<Space>
					<Button type="primary" htmlType="submit">
						Filter
					</Button>
					<Button onClick={handleReset}>Reset</Button>
				</Space>
			</Form.Item>
		</Form>
	);
};

export default TripFilter;
