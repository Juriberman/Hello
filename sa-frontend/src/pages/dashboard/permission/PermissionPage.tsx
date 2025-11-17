import { type TableColumnsType, type TableProps } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, { createStandardColumns } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';

import {
	type PermissionDataType,
	type PermissionFieldType,
	mapRecordToField,
	permissionFetcher,
} from './permission.table';

const permissionColumns: TableColumnsType<PermissionDataType> = [
	{
		title: 'id',
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		width: 'max-content',
		fixed: 'left',
	},
	{ title: 'name', dataIndex: 'name', sorter: true },
	{ title: 'resource', dataIndex: 'resource', sorter: true },
	{ title: 'action', dataIndex: 'action', sorter: true },
	{ title: 'description', dataIndex: 'description', sorter: true },
	...createStandardColumns<PermissionDataType>(),
];

const PermissionPage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();

	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(permissionFetcher);

	useEffect(() => {
		if (error) {
			messageApi.open({ type: 'error', content: error });
		}
	}, [error, messageApi]);

	const handleOnRefresh = () => {
		refetch();
	};

	const handleOnSeach = (term: string) => {
		setSearchTerm(term);
	};

	const handleTableChange: TableProps<PermissionDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<PermissionFieldType, PermissionDataType>
				title="model / permissons"
				data={data || []}
				loading={loading}
				columns={permissionColumns}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapRecordToField}
				onSearch={handleOnSeach}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default PermissionPage;
