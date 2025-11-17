import { Form, Input, InputNumber, Select, Skeleton } from 'antd';

import type { RenderFormProps } from '@/components/GenericDataTable';
import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { stationService } from '@/services/stationService';

import type { MetaOption, RouteFieldType } from './route.table';

const stationOptionFetcher: FetchFunction<MetaOption[]> = async (_, signal) => {
	const result = await stationService.getStations({ pagination: { page: 0, page_size: 100 } }, signal);

	if (signal.aborted) {
		return;
	}

	if (!result.success) {
		throw new Error(result.message);
	}

	const data: MetaOption[] = result.data.records.map((r) => ({
		key: r.id,
		value: r.id,
		label: r.name,
	}));

	return { data, total: result.data.pagination.total };
};

type Props = RenderFormProps<RouteFieldType>;

export const RouteForm: React.FC<Props> = ({ form, onSubmit }) => {
	const { data, loading } = useGenericData(stationOptionFetcher);

	if (loading) {
		return <Skeleton />;
	}

	return (
		<Form form={form} layout="vertical" onFinish={onSubmit}>
			<Form.Item name="id" label="id">
				<Input disabled />
			</Form.Item>

			<Form.Item name="origin_id" label="origin" rules={[{ required: true }]}>
				<Select
					options={data}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>

			<Form.Item name="destination_id" label="destination" rules={[{ required: true }]}>
				<Select
					options={data}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>

			<Form.Item name="distance_km" label="distance">
				<InputNumber style={{ width: '100%' }} step={0.1} addonAfter="km" />
			</Form.Item>

			<Form.Item name="duration_hours" label="duration">
				<InputNumber style={{ width: '100%' }} step={0.1} addonAfter="hr" />
			</Form.Item>
		</Form>
	);
};
