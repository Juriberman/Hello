import { type TableColumnsType, type TableProps } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, { type RenderForm, createStandardColumns } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { stationService } from '@/services/stationService';

import { StationForm } from './StationForm';
import {
	type StationDataType,
	type StationFieldType,
	mapStationRecordToStationField,
	stationFetcher,
} from './station.table';

const stationColumns: TableColumnsType<StationDataType> = [
	{
		title: 'id',
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		width: 'max-content',
		fixed: 'left',
	},
	{
		title: 'name',
		dataIndex: 'name',
		sorter: true,
	},
	{
		title: 'province',
		dataIndex: 'province',
		sorter: true,
	},
	...createStandardColumns<StationDataType>(),
];

const renderStationForm: RenderForm<StationFieldType> = (form, onSubmit, mode) => (
	<StationForm form={form} onSubmit={onSubmit} mode={mode} />
);

const StationPage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();

	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(stationFetcher);

	useEffect(() => {
		if (error) {
			messageApi.open({ type: 'error', content: error });
		}
	}, [error, messageApi]);

	const handleOnRefresh = () => {
		refetch();
	};

	const handleAddStation = async (values: StationFieldType) => {
		try {
			const result = await stationService.createStation({
				name: values.name,
				province: values.province,
			});
			if (!result.success) {
				throw new Error(result.message);
			}

			messageApi.open({ type: 'success', content: 'station created successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditStation = async (values: StationFieldType) => {
		try {
			const updateStationResponse = await stationService.updateStation(values.id, {
				name: values.name,
				province: values.province,
			});
			if (!updateStationResponse.success) {
				throw new Error(updateStationResponse.message);
			}

			messageApi.open({ type: 'success', content: 'station updated successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeleteStations = async (ids: React.Key[]) => {
		const validIds = ids.map((ids) => Number(ids)).filter((id) => !isNaN(id));
		try {
			const result = await stationService.deleteStations(validIds);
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

	const handleTableChange: TableProps<StationDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<StationFieldType, StationDataType>
				title="model / stations"
				data={data || []}
				loading={loading}
				columns={stationColumns}
				renderForm={renderStationForm}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapStationRecordToStationField}
				onAdd={handleAddStation}
				onEdit={handleEditStation}
				onDelete={handleDeleteStations}
				onSearch={handleOnSeach}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default StationPage;
