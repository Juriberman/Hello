import { Button, DatePicker, Form, Input, Select, Space } from 'antd';
import type { Dayjs } from 'dayjs';
import React from 'react';

import { useGenericData } from '@/hooks/useGenericData';

import { type MetaOption, staffStatusOptionFetcher } from './staff.table';

const { RangePicker } = DatePicker;

type StaffFilterProps = { onFilter: (filter: string) => void };

type StaffSearchParams = {
	search?: string; // code / name / phone / email
	status_id?: number;
	created_at?: [Dayjs, Dayjs];
	updated_at?: [Dayjs, Dayjs];
};

// see the gamma definition (BNF) in "sa-backend/pkg/dynamic_query/parser.go"
// dynamic_query ยังไม่รองรับ grouping ⇒ ใช้แพทเทิร์นเดียวกับ Passenger
function buildStaffSearchFilter(params: StaffSearchParams): string {
	const { search, status_id, created_at, updated_at } = params;
	const filters: string[] = [];

	if (status_id) filters.push(`status_id = ${status_id}`);

	if (created_at) {
		const [b, e] = created_at;
		filters.push(`created_at > '${b.format('YYYY-MM-DD HH:mm:ss')}'`);
		filters.push(`created_at < '${e.format('YYYY-MM-DD HH:mm:ss')}'`);
	}

	if (updated_at) {
		const [b, e] = updated_at;
		filters.push(`updated_at > '${b.format('YYYY-MM-DD HH:mm:ss')}'`);
		filters.push(`updated_at < '${e.format('YYYY-MM-DD HH:mm:ss')}'`);
	}

	const base = filters.join(' AND ');
	if (search) {
		if (base) {
			return (
				`code ~ '${search}' AND ${base} ` +
				`OR name ~ '${search}' AND ${base} ` +
				`OR phone ~ '${search}' AND ${base} ` +
				`OR email ~ '${search}' AND ${base}`
			);
		}
		return `code ~ '${search}' OR name ~ '${search}' OR phone ~ '${search}' OR email ~ '${search}'`;
	}
	return base;
}

const StaffFilter: React.FC<StaffFilterProps> = ({ onFilter }) => {
	const { data: statusData } = useGenericData<MetaOption[]>(staffStatusOptionFetcher);
	const statusOptions = statusData ?? [];
	const [form] = Form.useForm();

	const handleFinish = (values: StaffSearchParams) => onFilter(buildStaffSearchFilter(values));
	const handleReset = () => {
		form.resetFields();
		onFilter('');
	};

	return (
		<Form form={form} layout="inline" onFinish={handleFinish} style={{ gap: '8px 0' }}>
			<Form.Item name="search">
				<Input.Search
					variant="filled"
					placeholder="Search by code, name, phone, or email"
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
					options={statusOptions}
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

export default StaffFilter;
