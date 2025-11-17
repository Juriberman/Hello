import { Button, DatePicker, Form, Input, Select, Space } from 'antd';
import type { Dayjs } from 'dayjs';
import React from 'react';

import { useGenericData } from '@/hooks/useGenericData';
import { type FetchFunction } from '@/hooks/useGenericData';
import { stationService } from '@/services/stationService';
import { vehicleService } from '@/services/vehicleService';

import type { MetaOption } from './vehicle.table';

const { RangePicker } = DatePicker;

type VehicleFilterProps = {
	onFilter: (filter: string) => void;
};

type VehicleSearchParams = {
	search?: string;
	type_id?: number;
	status_id?: number;
	current_station_id?: number;
	created_at?: [Dayjs, Dayjs];
	updated_at?: [Dayjs, Dayjs];
};

// ================== build filter string ==================
function buildVehicleSearchFilter(params: VehicleSearchParams): string {
	const { search, type_id, status_id, current_station_id, created_at, updated_at } = params;
	const filters: string[] = [];

	if (type_id) filters.push(`type_id = ${type_id}`);
	if (status_id) filters.push(`status_id = ${status_id}`);
	if (current_station_id) filters.push(`current_station_id = ${current_station_id}`);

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

	const filter = filters.join(' AND ');

	// รองรับ search keyword
	if (search) {
		if (filter) {
			return `license_plate ~ '${search}' AND ${filter} OR model ~ '${search}' AND ${filter}`;
		}
		return `license_plate ~ '${search}' OR model ~ '${search}'`;
	}

	return filter;
}

// ================== meta fetcher ==================
const vehicleMetaFetcher: FetchFunction<{
	types: MetaOption[];
	statuses: MetaOption[];
	stations: MetaOption[];
}> = async (_, signal) => {
	const [typesRes, statusesRes, stationsRes] = await Promise.all([
		vehicleService.getVehicleTypes({ pagination: { page: 0, page_size: 100 } }, signal),
		vehicleService.getVehicleStatuses({ pagination: { page: 0, page_size: 100 } }, signal),
		stationService.getStations({ pagination: { page: 0, page_size: 100 } }, signal),
	]);

	if (signal.aborted) return;

	if (!typesRes.success) throw new Error(typesRes.message);
	if (!statusesRes.success) throw new Error(statusesRes.message);
	if (!stationsRes.success) throw new Error(stationsRes.message);

	return {
		data: {
			types: typesRes.data.records.map((t) => ({ key: t.id, value: t.id, label: t.type_name })),
			statuses: statusesRes.data.records.map((s) => ({ key: s.id, value: s.id, label: s.type_name })),
			stations: stationsRes.data.records.map((s) => ({ key: s.id, value: s.id, label: s.name })),
		},
		total: 0,
	};
};

// ================== component ==================
const VehicleFilter: React.FC<VehicleFilterProps> = ({ onFilter }) => {
	const { data } = useGenericData(vehicleMetaFetcher);
	const [form] = Form.useForm();

	const handleFinish = (values: VehicleSearchParams) => {
		const filter = buildVehicleSearchFilter(values);
		onFilter(filter);
	};

	const handleReset = () => {
		form.resetFields();
		onFilter('');
	};

	return (
		<Form form={form} layout="inline" onFinish={handleFinish} style={{ gap: '8px 0' }}>
			<Form.Item name="search">
				<Input.Search
					variant="filled"
					placeholder="Search by license plate or model"
					allowClear
					onSearch={() => form.submit()}
					style={{ width: 280 }}
				/>
			</Form.Item>

			<Form.Item name="type_id">
				<Select placeholder="Select Type" allowClear style={{ width: 160 }} options={data?.types} />
			</Form.Item>

			<Form.Item name="status_id">
				<Select placeholder="Select Status" allowClear style={{ width: 160 }} options={data?.statuses} />
			</Form.Item>

			<Form.Item name="current_station_id">
				<Select placeholder="Select Station" allowClear style={{ width: 180 }} options={data?.stations} />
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

export default VehicleFilter;
