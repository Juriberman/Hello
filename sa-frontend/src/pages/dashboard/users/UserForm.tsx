import { Form, Input, Select, Skeleton } from 'antd';

import { type RenderFormProps } from '@/components/GenericDataTable';
import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { roleService } from '@/services/roleService';

import { UserPasswordFiled } from './UserPasswordField';
import type { MetaOption, UserFieldType } from './user.table';

const roleOptionFetcher: FetchFunction<MetaOption[]> = async (_, signal) => {
	const result = await roleService.getRoles({ pagination: { page: 0, page_size: 100 } }, signal);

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

type Props = RenderFormProps<UserFieldType>;

export const UserForm: React.FC<Props> = ({ form, onSubmit, mode }) => {
	const { data, loading } = useGenericData(roleOptionFetcher);

	if (loading) {
		return <Skeleton />;
	}

	return (
		<Form form={form} layout="vertical" onFinish={onSubmit} variant="filled">
			<Form.Item name="id" label="id">
				<Input disabled />
			</Form.Item>
			<Form.Item
				name="email"
				label="email"
				rules={[
					{ required: true, message: 'please enter email' },
					{ type: 'email', message: 'the input is not valid E-mail!' },
				]}
			>
				<Input autoComplete="off" />
			</Form.Item>
			<UserPasswordFiled mode={mode} />
			<Form.Item name="roles" label="roles">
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
