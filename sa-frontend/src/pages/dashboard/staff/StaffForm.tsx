import { Form, Input, InputNumber, Select, Skeleton } from 'antd';

import type { RenderFormProps } from '@/components/GenericDataTable';
import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { staffService } from '@/services/staffService';

import type { MetaOption, StaffFieldType } from './staff.table';

type Props = RenderFormProps<StaffFieldType>;

const statusOptionFetcher: FetchFunction<MetaOption[]> = async (_, signal) => {
	const result = await staffService.getStaffStatuses({ pagination: { page: 0, page_size: 100 } }, signal);

	if (signal.aborted) {
		return;
	}

	if (!result.success) {
		throw new Error(result.message);
	}

	const data: MetaOption[] = result.data.records.map((r) => ({
		key: r.id,
		value: r.id,
		label: r.status,
	}));

	return { data, total: result.data.pagination.total };
};
export const StaffForm: React.FC<Props> = ({ form, onSubmit }) => {
	const { data, loading } = useGenericData(statusOptionFetcher);

	if (loading) {
		return <Skeleton />;
	}

	return (
		<Form form={form} layout="vertical" onFinish={onSubmit}>
			<Form.Item name="id" label="id">
				<Input disabled />
			</Form.Item>

			<Form.Item name="code" label="code" rules={[{ required: true, message: 'please enter code' }]}>
				<Input />
			</Form.Item>

			<Form.Item name="name" label="name" rules={[{ required: true, message: 'please enter name' }]}>
				<Input />
			</Form.Item>

			<Form.Item
				name="phone"
				label="phone"
				rules={[{ required: true, message: 'please enter phone number' }]}
			>
				<Input />
			</Form.Item>

			<Form.Item name="email" label="email" rules={[{ required: true, message: 'please enter email' }]}>
				<Input type="email" />
			</Form.Item>

			<Form.Item
				name="position"
				label="position"
				rules={[{ required: true, message: 'please enter position' }]}
			>
				<Input />
			</Form.Item>

			<Form.Item
				name="status_id"
				label="status"
				rules={[{ required: true, message: 'please enter status id' }]}
			>
				<Select
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
					style={{ width: '100%' }}
					options={data}
				/>
			</Form.Item>

			<Form.Item
				name="salary"
				label="salary"
				rules={[
					{ required: true, message: 'salary is required' }, // ถ้าโหมดแก้ไขไม่อยากบังคับ กำหนดเงื่อนไขเอา
					{ type: 'number', min: 0 },
				]}
			>
				<InputNumber min={0} step={100} style={{ width: '100%' }} />
			</Form.Item>
		</Form>
	);
};
