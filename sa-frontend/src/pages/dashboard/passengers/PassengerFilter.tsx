import { Button, DatePicker, Form, Input, Select, Space } from 'antd';
import type { Dayjs } from 'dayjs';
import React from 'react';

import { useGenericData } from '@/hooks/useGenericData';

import { passengerMetaOptionFetcher } from './passenger.table';

const { RangePicker } = DatePicker;

type PassengerFilterProps = {
	onFilter: (filter: string) => void;
};

type PassengerSearchParams = {
	search?: string;
	status_id?: number;
	created_at?: [Dayjs, Dayjs];
	updated_at?: [Dayjs, Dayjs];
};

// see the gamma definition (BNF) in "sa-backend/pkg/dynamic_query/parser.go"
function buildPassengerSearchFilter(params: PassengerSearchParams): string {
	const { search, status_id, created_at, updated_at } = params;
	const filters: string[] = [];

	if (status_id) {
		filters.push(`status_id = ${status_id}`);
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

	const filter = filters.join(' AND ');

	// work around
	// grouping is not supported in our dynamic_query thing
	if (search) {
		if (filter) {
			return `name ~ '${search}' AND ${filter} OR phone ~ '${search}' AND ${filter} OR citizen_id ~ '${search}' AND ${filter}`;
		}
		return `name ~ '${search}' OR phone ~ '${search}' OR citizen_id ~ '${search}'`;
	}

	return filter;
}

const PassengerFilter: React.FC<PassengerFilterProps> = ({ onFilter }) => {
	const { data } = useGenericData(passengerMetaOptionFetcher);
	const [form] = Form.useForm();

	// infer the type from the FORM!!!
	const handleFinish = (values: PassengerSearchParams) => {
		const filter = buildPassengerSearchFilter(values);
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
					placeholder="Search by name, phone, or citizen ID"
					allowClear
					onSearch={() => form.submit()}
					style={{ width: 320 }}
				/>
			</Form.Item>

			<Form.Item name="status_id">
				<Select
					variant="filled"
					placeholder="Select Status"
					allowClear
					style={{ width: 160 }}
					options={data?.statuses || []}
				/>
			</Form.Item>

			<Form.Item name="created_at">
				<RangePicker variant="filled" placeholder={['Created from', 'Created to']} />
			</Form.Item>

			<Form.Item name="updated_at">
				<RangePicker variant="filled" placeholder={['Updated from', 'Updated to']} />
			</Form.Item>

			<Form.Item style={{ marginLeft: 'auto', marginRight: 0 }}>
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

export default PassengerFilter;
