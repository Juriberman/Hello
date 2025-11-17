import { Form, Input } from 'antd';

import type { RenderFormProps } from '@/components/GenericDataTable';

import type { StationFieldType } from './station.table';

type Props = RenderFormProps<StationFieldType>;

export const StationForm: React.FC<Props> = ({ form, onSubmit }) => {
	return (
		<Form form={form} layout="vertical" onFinish={onSubmit}>
			<Form.Item name="id" label="id">
				<Input disabled />
			</Form.Item>
			<Form.Item name="name" label="name" rules={[{ required: true, message: 'please enter name' }]}>
				<Input />
			</Form.Item>

			<Form.Item
				name="province"
				label="province"
				rules={[{ required: true, message: 'please enter province' }]}
			>
				<Input />
			</Form.Item>
		</Form>
	);
};
