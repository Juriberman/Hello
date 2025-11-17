import { Form, Input, Select, Skeleton } from 'antd';

import type { RenderFormProps } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';

import { type PassengerFieldType, passengerMetaOptionFetcher } from './passenger.table';

type Props = RenderFormProps<PassengerFieldType>;

export const PassengerForm: React.FC<Props> = ({ form, onSubmit }) => {
	const { data, loading } = useGenericData(passengerMetaOptionFetcher);

	if (loading) {
		return <Skeleton />;
	}

	return (
		<Form form={form} layout="vertical" onFinish={onSubmit}>
			<Form.Item name="id" label="id">
				<Input disabled />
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

			<Form.Item
				name="citizen_id"
				label="citizen id"
				rules={[{ required: true, message: 'please enter citizen ID' }]}
			>
				<Input />
			</Form.Item>

			<Form.Item name="user_id" label="user" rules={[]}>
				<Select
					options={data?.users}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>

			<Form.Item name="status_id" label="status" rules={[{ required: true }]}>
				<Select
					options={data?.statuses}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>
		</Form>
	);
};
