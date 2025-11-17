import { Form, Input, Select, Skeleton } from 'antd';

import type { RenderFormProps } from '@/components/GenericDataTable';
import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { permissionService } from '@/services/permissionService';

import type { MetaOption, RoleFiledType } from './role.table';

const permissionOptionFetcher: FetchFunction<MetaOption[]> = async (_, signal) => {
	const result = await permissionService.getPermissions(
		{ pagination: { page: 0, page_size: 100 } },
		signal,
	);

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

type Props = RenderFormProps<RoleFiledType>;

export const RoleForm: React.FC<Props> = ({ form, onSubmit }) => {
	const { data, loading } = useGenericData(permissionOptionFetcher);

	if (loading) {
		return <Skeleton />;
	}

	return (
		<Form form={form} layout="vertical" onFinish={onSubmit} variant="filled">
			<Form.Item name="id" label="id">
				<Input disabled />
			</Form.Item>
			<Form.Item name="name" label="name" rules={[{ required: true, message: 'please enter name' }]}>
				<Input />
			</Form.Item>
			<Form.Item
				name="description"
				label="description"
				rules={[{ required: true, message: 'please enter description' }]}
			>
				<Input />
			</Form.Item>
			<Form.Item name="permissions" label="permissions">
				<Select
					mode="multiple"
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
					style={{ width: '100%' }}
					options={data}
				/>
			</Form.Item>
		</Form>
	);
};
