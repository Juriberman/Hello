import { type TableColumnsType, type TableProps, Tag } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, { type RenderForm, createStandardColumns } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { roleService } from '@/services/roleService';

import { RoleForm } from './RoleForm';
import { type RoleDataType, type RoleFiledType, mapRoleRecordToRoleField, roleFetcher } from './role.table';

const roleColumns: TableColumnsType<RoleDataType> = [
	{
		title: 'id',
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		width: 'max-content',
		fixed: 'left',
	},
	{ title: 'name', dataIndex: 'name', sorter: true },
	{ title: 'description', dataIndex: 'description', sorter: true },
	{
		title: 'permissions',
		dataIndex: 'permissions',
		render: (permissions: RoleDataType['permissions']) => (
			<span>
				{permissions.map((permission) => {
					return <Tag key={permission.value}>{permission.label}</Tag>;
				})}
			</span>
		),
	},
	...createStandardColumns<RoleDataType>(),
];

const renderRoleForm: RenderForm<RoleFiledType> = (form, onSubmit, mode) => (
	<RoleForm form={form} onSubmit={onSubmit} mode={mode} />
);

const RolePage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();

	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(roleFetcher);

	useEffect(() => {
		if (error) {
			messageApi.open({ type: 'error', content: error });
		}
	}, [error, messageApi]);

	const handleOnRefresh = () => {
		refetch();
	};

	const handleAddRole = async (values: RoleFiledType) => {
		try {
			const createRoleResult = await roleService.createRole({
				name: values.name,
			});
			if (!createRoleResult.success) {
				throw new Error(createRoleResult.message);
			}

			const newRole = createRoleResult.data;

			const assignPermissionResult = await roleService.assignPermission(newRole.id, values.permissions);
			if (!assignPermissionResult.success) {
				throw new Error(assignPermissionResult.message);
			}

			messageApi.open({ type: 'success', content: 'role created successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditRole = async (values: RoleFiledType) => {
		try {
			const assignPermissionResult = await roleService.assignPermission(values.id, values.permissions);
			if (!assignPermissionResult.success) {
				throw new Error(assignPermissionResult.message);
			}

			const updateRoleResponse = await roleService.updateRole(values.id, {
				name: values.name,
			});
			if (!updateRoleResponse.success) {
				throw new Error(updateRoleResponse.message);
			}

			messageApi.open({ type: 'success', content: 'role updated successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeleteRoles = async (ids: React.Key[]) => {
		for (let id of ids) {
			if (isNaN(Number(id))) {
				console.warn('invalid id: ' + id);
				continue;
			}
			id = Number(id);

			try {
				const roles = await roleService.deleteRole(id);
				if (!roles.success) {
					throw new Error(roles.message);
				}
			} catch (error) {
				console.error(error);
				messageApi.open({
					type: 'error',
					content: error instanceof Error ? error.message : 'an unexpected error occurred',
				});

				return;
			}
		}

		messageApi.open({ type: 'success', content: 'roles deleted successfully' });
		refetch();
	};

	const handleOnSeach = (term: string) => {
		setSearchTerm(term);
	};

	const handleTableChange: TableProps<RoleDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<RoleFiledType, RoleDataType>
				title="model / roles"
				data={data || []}
				loading={loading}
				columns={roleColumns}
				renderForm={renderRoleForm}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapRoleRecordToRoleField}
				onAdd={handleAddRole}
				onEdit={handleEditRole}
				onDelete={handleDeleteRoles}
				onSearch={handleOnSeach}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default RolePage;
