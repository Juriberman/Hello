import { type TableColumnsType, type TableProps, Tag } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, { type RenderForm, createStandardColumns } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { rbacService } from '@/services/rbacService';
import { userService } from '@/services/userService';

import { UserForm } from './UserForm';
import { type UserDataType, type UserFieldType, mapUserRecordToUserField, userFetcher } from './user.table';

const userColumns: TableColumnsType<UserDataType> = [
	{
		title: 'id',
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		width: 'max-content',
		fixed: 'left',
	},
	{
		title: 'email',
		dataIndex: 'email',
		sorter: true,
	},
	{
		title: 'roles',
		dataIndex: 'roles',
		render: (roles: UserDataType['roles']) => (
			<span>
				{roles.map((role) => {
					return <Tag key={role.value}>{role.label}</Tag>;
				})}
			</span>
		),
	},
	...createStandardColumns<UserDataType>(),
];

const renderUserForm: RenderForm<UserFieldType> = (form, onSubmit, mode) => (
	<UserForm form={form} onSubmit={onSubmit} mode={mode} />
);

export const UserPage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();

	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(userFetcher);

	useEffect(() => {
		if (error) {
			messageApi.open({ type: 'error', content: error });
		}
	}, [error, messageApi]);

	const handleOnRefresh = () => {
		refetch();
	};

	const handleAddUser = async (values: UserFieldType) => {
		try {
			const createUserResult = await userService.createUser({
				email: values.email,
				password: values.password,
			});
			if (!createUserResult.success) {
				throw new Error(createUserResult.message);
			}

			const newUser = createUserResult.data;
			await rbacService.assignRolesToUser(newUser.id, values.roles);

			messageApi.open({ type: 'success', content: 'user created successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditUser = async (values: UserFieldType) => {
		try {
			const assignRoleResult = await rbacService.assignRolesToUser(values.id, values.roles);
			if (!assignRoleResult.success) {
				throw new Error(assignRoleResult.message);
			}

			const updateUserResult = await userService.updateUser(values.id, {
				email: values.email,
				password: values.password,
			});
			if (!updateUserResult.success) {
				throw new Error(updateUserResult.message);
			}

			messageApi.open({ type: 'success', content: 'user updated successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeleteUsers = async (ids: React.Key[]) => {
		const validIds = ids.map((ids) => Number(ids)).filter((id) => !isNaN(id));
		try {
			const result = await userService.deleteUsers(validIds);
			if (!result.success) {
				throw new Error(result.message);
			}
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleOnSeach = (term: string) => {
		setSearchTerm(term);
	};

	const handleTableChange: TableProps<UserDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<UserFieldType, UserDataType>
				title="model / users"
				data={data || []}
				loading={loading}
				columns={userColumns}
				renderForm={renderUserForm}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapUserRecordToUserField}
				onAdd={handleAddUser}
				onEdit={handleEditUser}
				onDelete={handleDeleteUsers}
				onSearch={handleOnSeach}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default UserPage;
