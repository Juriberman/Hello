import { type TableColumnsType, type TableProps, Tag } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, {
	type RenderFilter,
	type RenderForm,
	createStandardColumns,
} from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { staffService } from '@/services/staffService';

import StaffFilter from './StaffFilter';
import { StaffForm } from './StaffForm';
import {
	type StaffDataType,
	type StaffFieldType,
	mapStaffRecordToStaffField,
	staffFetcher,
} from './staff.table';

const staffColumns: TableColumnsType<StaffDataType> = [
	{
		title: 'id',
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		width: 'max-content',
		fixed: 'left',
	},
	{ title: 'code', dataIndex: 'code', sorter: true },
	{ title: 'name', dataIndex: 'name', sorter: true },
	{ title: 'phone', dataIndex: 'phone', sorter: true },
	{ title: 'email', dataIndex: 'email', sorter: true },
	{ title: 'position', dataIndex: 'position', sorter: true },
	{ title: 'salary', dataIndex: 'salary', sorter: true },
	{
		title: 'status',
		dataIndex: 'status',
		render: (status: StaffDataType['status']) => <Tag>{status || '—'}</Tag>,
	},
	...createStandardColumns<StaffDataType>(),
];

const StaffPage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();
	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(staffFetcher);

	useEffect(() => {
		if (error) {
			messageApi.open({ type: 'error', content: error });
		}
	}, [error, messageApi]);

	const renderStaffForm: RenderForm<StaffFieldType> = (form, onSubmit, mode) => (
		<StaffForm form={form} onSubmit={onSubmit} mode={mode} />
	);

	const renderStaffFilter: RenderFilter = (onFilter) => <StaffFilter onFilter={onFilter} />;

	const handleOnRefresh = () => {
		refetch();
	};

	const handleAddStaff = async (values: StaffFieldType) => {
		try {
			const r = await staffService.createStaff({
				code: values.code,
				name: values.name,
				phone: values.phone,
				email: values.email,
				position: values.position,
				salary: values.salary,
				status_id: values.status_id,
			});
			if (!r.success) throw new Error(r.message);

			messageApi.open({ type: 'success', content: 'staff created successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditStaff = async (values: StaffFieldType) => {
		try {
			const r = await staffService.updateStaff(values.id, {
				code: values.code,
				name: values.name,
				phone: values.phone,
				email: values.email,
				position: values.position,
				salary: values.salary,
				status_id: values.status_id,
			});
			if (!r.success) throw new Error(r.message);

			messageApi.open({ type: 'success', content: 'staff updated successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeleteStaffs = async (ids: React.Key[]) => {
		const validIds = ids.map((ids) => Number(ids)).filter((id) => !isNaN(id));
		try {
			const r = await staffService.deleteStaffs(validIds);
			if (!r.success) throw new Error(r.message);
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

	const handleTableChange: TableProps<StaffDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<StaffFieldType, StaffDataType>
				title="model / staffs"
				data={data || []}
				loading={loading}
				columns={staffColumns}
				renderForm={renderStaffForm}
				renderFilter={renderStaffFilter}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapStaffRecordToStaffField}
				onAdd={handleAddStaff}
				onEdit={handleEditStaff}
				onDelete={handleDeleteStaffs}
				onSearch={handleOnSeach}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default StaffPage;
