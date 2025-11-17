import { type TableColumnsType, type TableProps, Tag } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, {
	type RenderFilter,
	type RenderForm,
	createStandardColumns,
} from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { baggageService } from '@/services/baggageService';

import BaggageFilter from './BaggageFilter';
import {
	type BaggageDataType,
	type BaggageFieldType,
	baggageFetcher,
	mapBaggageRecordToBaggageField,
} from './baggage.table';
import { BaggageForm } from './baggageForm';

const baggageColumns: TableColumnsType<BaggageDataType> = [
	{
		title: 'id',
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		width: 'max-content',
		fixed: 'left',
	},
	{ title: 'baggage_id', dataIndex: 'baggage_id', sorter: true },
	{ title: 'weight', dataIndex: 'weight', sorter: true },
	{ title: 'passenger', dataIndex: 'passenger', sorter: true },
	{
		title: 'trip_id',
		dataIndex: 'trip_id',
		sorter: true,
		render: (v: BaggageDataType['trip_id']) => v ?? '—',
	},
	{ title: 'type', dataIndex: 'type', sorter: true },
	{
		title: 'status',
		dataIndex: 'status',
		render: (status: BaggageDataType['status']) => <Tag>{status || '—'}</Tag>,
	},

	...createStandardColumns<BaggageDataType>(),
];

const BaggagePage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();
	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(baggageFetcher);

	useEffect(() => {
		if (error) {
			messageApi.open({ type: 'error', content: error });
		}
	}, [error, messageApi]);

	const renderBaggageForm: RenderForm<BaggageFieldType> = (form, onSubmit, mode) => (
		<BaggageForm form={form} onSubmit={onSubmit} mode={mode} />
	);

	const renderBaggageFilter: RenderFilter = (onFilter) => <BaggageFilter onFilter={onFilter} />;

	const handleOnRefresh = () => {
		refetch();
	};

	const handleAddBaggage = async (values: BaggageFieldType) => {
		try {
			const r = await baggageService.createBaggage({
				baggage_id: values.baggage_id,
				weight: values.weight,
				passenger_id: values.passenger_id,
				trip_id: values.trip_id,
				baggage_type_id: values.baggage_type_id,
				baggage_status_id: values.baggage_status_id,
			});
			if (!r.success) throw new Error(r.message);

			messageApi.open({ type: 'success', content: 'baggage created successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditBaggage = async (values: BaggageFieldType) => {
		try {
			const r = await baggageService.updateBaggage(values.id, {
				baggage_id: values.baggage_id,
				weight: values.weight,
				passenger_id: values.passenger_id,
				trip_id: values.trip_id,
				baggage_type_id: values.baggage_type_id,
				baggage_status_id: values.baggage_status_id,
			});
			if (!r.success) throw new Error(r.message);

			messageApi.open({ type: 'success', content: 'baggage updated successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeleteBaggages = async (ids: React.Key[]) => {
		const validIds = ids.map((id) => Number(id)).filter((id) => !Number.isNaN(id));
		try {
			const r = await baggageService.deleteBaggages(validIds);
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

	const handleTableChange: TableProps<BaggageDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<BaggageFieldType, BaggageDataType>
				title="model / baggages"
				data={data || []}
				loading={loading}
				columns={baggageColumns}
				renderForm={renderBaggageForm}
				renderFilter={renderBaggageFilter}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapBaggageRecordToBaggageField}
				onAdd={handleAddBaggage}
				onEdit={handleEditBaggage}
				onDelete={handleDeleteBaggages}
				onSearch={handleOnSeach}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default BaggagePage;
