import { Button, DatePicker, Form, Input, Select, Space } from 'antd';
import type { Dayjs } from 'dayjs';
import React from 'react';

import { useGenericData } from '@/hooks/useGenericData';

import { baggageStatusOptionFetcher, baggageTypeOptionFetcher } from './baggage.table';
import type { MetaOption } from './baggage.table';

const { RangePicker } = DatePicker;

type BaggageFilterProps = { onFilter: (filter: string) => void };

type BaggageSearchParams = {
	search?: string;
	baggage_status_id?: number;
	baggage_type_id?: number;
	created_at?: [Dayjs, Dayjs];
	updated_at?: [Dayjs, Dayjs];
};

const SEARCH_FIELDS = ['baggage_id', 'passenger.name', 'passenger.phone', 'passenger.citizen_id'] as const;

// see the gamma definition (BNF) in "sa-backend/pkg/dynamic_query/parser.go"
function buildBaggageSearchFilter(params: BaggageSearchParams): string {
	const { search, baggage_status_id, baggage_type_id, created_at, updated_at } = params;
	const filters: string[] = [];

	if (baggage_status_id) filters.push(`baggage_status_id = ${baggage_status_id}`);
	if (baggage_type_id) filters.push(`baggage_type_id = ${baggage_type_id}`);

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

	const base = filters.join(' AND ');

	// work around: grouping is not supported
	if (search) {
		// ป้องกัน ' ใน search หลุดไปพัง query
		const s = search.replace(/'/g, "''");

		if (base) {
			// field1 ~ 's' AND base OR field2 ~ 's' AND base ...
			return SEARCH_FIELDS.map((f) => `${f} ~ '${s}' AND ${base}`).join(' OR ');
		}
		// field1 ~ 's' OR field2 ~ 's' ...
		return SEARCH_FIELDS.map((f) => `${f} ~ '${s}'`).join(' OR ');
	}

	return base;
}

const BaggageFilter: React.FC<BaggageFilterProps> = ({ onFilter }) => {
	const { data: statusData } = useGenericData<MetaOption[]>(baggageStatusOptionFetcher);
	const { data: typeData } = useGenericData<MetaOption[]>(baggageTypeOptionFetcher);
	const statusOptions = statusData ?? [];
	const typeOptions = typeData ?? [];

	const [form] = Form.useForm();

	const handleFinish = (values: BaggageSearchParams) => onFilter(buildBaggageSearchFilter(values));
	const handleReset = () => {
		form.resetFields();
		onFilter('');
	};

	return (
		<Form form={form} layout="inline" onFinish={handleFinish} style={{ gap: '8px 0' }}>
			<Form.Item name="search">
				<Input.Search
					variant="filled"
					placeholder="Search by baggage ID, passenger name/phone/citizen ID"
					allowClear
					onSearch={() => form.submit()}
					style={{ width: 320 }}
				/>
			</Form.Item>

			<Form.Item name="baggage_type_id">
				<Select
					variant="filled"
					placeholder="Select Type"
					allowClear
					style={{ width: 160 }}
					options={typeOptions}
				/>
			</Form.Item>

			<Form.Item name="baggage_status_id">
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

export default BaggageFilter;
