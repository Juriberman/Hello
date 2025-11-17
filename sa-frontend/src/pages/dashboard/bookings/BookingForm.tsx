import { Form, Input, InputNumber, Select, Skeleton } from 'antd';

import type { RenderFormProps } from '@/components/GenericDataTable';
import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { tripService } from '@/services/tripService';

import type { BookingFieldType, MetaOption } from './booking.table';

const tripOptionFetcher: FetchFunction<MetaOption[]> = async (_, signal) => {
	const result = await tripService.getTrips({ pagination: { page: 0, page_size: 100 } }, signal);

	if (signal.aborted) {
		return;
	}

	if (!result.success) {
		throw new Error(result.message);
	}

	const data: MetaOption[] = result.data.records.map((r) => ({
		key: r.id,
		value: r.id,
		label: r.id.toString(),
	}));

	return { data, total: result.data.pagination.total };
};

type Props = RenderFormProps<BookingFieldType>;

export const BookingForm: React.FC<Props> = ({ form, onSubmit }) => {
	const { data, loading } = useGenericData(tripOptionFetcher);

	if (loading) {
		return <Skeleton />;
	}

	return (
		<Form form={form} layout="vertical" onFinish={onSubmit}>
			<Form.Item name="id" label="id">
				<Input disabled />
			</Form.Item>

			<Form.Item name="trip_id" label="trip" rules={[{ required: true }]}>
				<Select
					options={data}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>

			<Form.Item name="status" label="status">
				<Input />
			</Form.Item>

			<Form.Item name="subtotal" label="subtotal">
				<InputNumber style={{ width: '100%' }} step={0.1} addonAfter="฿" />
			</Form.Item>

			<Form.Item name="discount_total" label="discount_total">
				<InputNumber style={{ width: '100%' }} step={0.1} addonAfter="฿" />
			</Form.Item>
		</Form>
	);
};
