import { Form, Input, InputNumber, Select } from 'antd';

import type { RenderFormProps } from '@/components/GenericDataTable';
import { discountType } from '@/types/promotion';

import type { PromotionFieldType } from './promotion.table';

type Props = RenderFormProps<PromotionFieldType>;

export const PromotionForm: React.FC<Props> = ({ form, onSubmit }) => {
	return (
		<Form form={form} layout="vertical" onFinish={onSubmit}>
			<Form.Item name="id" label="id">
				<Input disabled />
			</Form.Item>

			<Form.Item name="name" label="name" rules={[{ required: true, message: 'please enter name' }]}>
				<Input />
			</Form.Item>

			<Form.Item
				name="promotion_code"
				label="code"
				rules={[{ required: true, message: 'please enter promotion code' }]}
			>
				<Input />
			</Form.Item>

			<Form.Item name="description" label="description">
				<Input.TextArea rows={3} />
			</Form.Item>

			<Form.Item
				name="discount_type"
				label="discount type"
				rules={[{ required: true, message: 'please select discount type' }]}
			>
				<Select options={discountType} />
			</Form.Item>

			<Form.Item
				name="discount_value"
				label="discount value"
				rules={[{ required: true, type: 'number', min: 0, message: 'please enter discount value' }]}
			>
				<InputNumber style={{ width: '100%' }} step={1} />
			</Form.Item>

			<Form.Item name="usage_limit" label="usage limit">
				<InputNumber style={{ width: '100%' }} min={0} step={1} placeholder="(optional)" />
			</Form.Item>

			<Form.Item name="starts_at" label="starts at">
				<Input type="date" />
			</Form.Item>

			<Form.Item name="ends_at" label="ends at">
				<Input type="date" />
			</Form.Item>
		</Form>
	);
};

export default PromotionForm;
