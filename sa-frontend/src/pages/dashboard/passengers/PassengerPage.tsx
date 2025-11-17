import { type TableColumnsType, type TableProps, Tag } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, {
	type RenderFilter,
	type RenderForm,
	createStandardColumns,
} from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { passengerService } from '@/services/passengerService';

import PassengerFilter from './PassengerFilter';
import { PassengerForm } from './PassengerForm';
import {
	type PassengerDataType,
	type PassengerFieldType,
	mapPassengerRecordToPassengerField,
	passengerFetcher,
} from './passenger.table';

const passengerColumns: TableColumnsType<PassengerDataType> = [
	{
		title: 'id',
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		width: 'max-content',
		fixed: 'left',
	},
	{ title: 'name', dataIndex: 'name', sorter: true },
	{ title: 'phone', dataIndex: 'phone', sorter: true },
	{ title: 'citizen id', dataIndex: 'citizen_id', sorter: true },
	{
		title: 'status',
		dataIndex: 'status',
		render: (e: PassengerDataType['status']) => <Tag>{e.label}</Tag>,
	},
	{
		title: 'user',
		dataIndex: 'user',
		render: (e: PassengerDataType['user']) => <Tag>{e?.label}</Tag>,
	},
	...createStandardColumns<PassengerDataType>(),
];

const renderPassengerForm: RenderForm<PassengerFieldType> = (form, onSubmit, mode) => (
	<PassengerForm form={form} onSubmit={onSubmit} mode={mode} />
);

const renderPassengerFitler: RenderFilter = (onFilter) => <PassengerFilter onFilter={onFilter} />;

const PassengerPage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();
	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(passengerFetcher);

	useEffect(() => {
		if (error) {
			messageApi.open({ type: 'error', content: error });
		}
	}, [error, messageApi]);

	const handleOnRefresh = () => {
		refetch();
	};

	const handleAddPassenger = async (values: PassengerFieldType) => {
		try {
			const createPassengerResult = await passengerService.createPassenger({
				name: values.name,
				phone: values.phone,
				citizen_id: values.citizen_id,
				user_id: values.user_id,
				status_id: values.status_id,
			});
			if (!createPassengerResult.success) {
				throw new Error(createPassengerResult.message);
			}

			messageApi.open({ type: 'success', content: 'passenger created successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditPassenger = async (values: PassengerFieldType) => {
		try {
			const updatePassengerResult = await passengerService.updatePassenger(values.id, {
				name: values.name,
				phone: values.phone,
				citizen_id: values.citizen_id,
				user_id: values.user_id,
				status_id: values.status_id,
			});
			if (!updatePassengerResult.success) {
				throw new Error(updatePassengerResult.message);
			}

			messageApi.open({ type: 'success', content: 'passenger updated successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeletePassengers = async (ids: React.Key[]) => {
		const validIds = ids.map((ids) => Number(ids)).filter((id) => !isNaN(id));
		try {
			const result = await passengerService.deletePassengers(validIds);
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

	const handleTableChange: TableProps<PassengerDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<PassengerFieldType, PassengerDataType>
				title="model / passengers"
				data={data || []}
				loading={loading}
				columns={passengerColumns}
				renderForm={renderPassengerForm}
				renderFilter={renderPassengerFitler}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapPassengerRecordToPassengerField}
				onAdd={handleAddPassenger}
				onEdit={handleEditPassenger}
				onDelete={handleDeletePassengers}
				onSearch={handleOnSeach}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default PassengerPage;
