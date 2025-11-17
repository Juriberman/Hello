import { type TableColumnsType, type TableProps } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, { type RenderForm, createStandardColumns } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { routeService } from '@/services/routeService';

import { RouteForm } from './RouteForm';
import {
	type RouteDataType,
	type RouteFieldType,
	mapRouteRecordToRouteField,
	routeFetcher,
} from './route.table';

const routeColumns: TableColumnsType<RouteDataType> = [
	{
		title: 'id',
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		width: 'max-content',
		fixed: 'left',
	},
	{
		title: 'origin',
		dataIndex: 'origin',
		render: (s: RouteDataType['origin']) => s.label,
	},
	{
		title: 'destination',
		dataIndex: 'destination',
		render: (s: RouteDataType['destination']) => s.label,
	},
	{
		title: 'distance',
		dataIndex: 'distance_km',
		sorter: true,
		render: (d: RouteDataType['distance_km']) => `${d} km`,
	},
	{
		title: 'duration',
		dataIndex: 'duration_hours',
		sorter: true,
		render: (d: RouteDataType['duration_hours']) => `${d} hours`,
	},
	...createStandardColumns<RouteDataType>(),
];

const renderrouteForm: RenderForm<RouteFieldType> = (form, onSubmit, mode) => (
	<RouteForm form={form} onSubmit={onSubmit} mode={mode} />
);

const RoutePage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();

	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(routeFetcher);

	useEffect(() => {
		if (error) {
			messageApi.open({ type: 'error', content: error });
		}
	}, [error, messageApi]);

	const handleOnRefresh = () => {
		refetch();
	};

	const handleAddroute = async (values: RouteFieldType) => {
		try {
			const result = await routeService.createRoute({
				destination_id: values.destination_id,
				distance_km: values.distance_km,
				duration_hours: values.duration_hours,
				origin_id: values.origin_id,
			});
			if (!result.success) {
				throw new Error(result.message);
			}

			messageApi.open({ type: 'success', content: 'route created successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditroute = async (values: RouteFieldType) => {
		try {
			const updaterouteResponse = await routeService.updateRoute(values.id, {
				destination_id: values.destination_id,
				distance_km: values.distance_km,
				duration_hours: values.duration_hours,
				origin_id: values.origin_id,
			});
			if (!updaterouteResponse.success) {
				throw new Error(updaterouteResponse.message);
			}

			messageApi.open({ type: 'success', content: 'route updated successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeleteroutes = async (ids: React.Key[]) => {
		const validIds = ids.map((ids) => Number(ids)).filter((id) => !isNaN(id));
		try {
			const result = await routeService.deleteRoutes(validIds);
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

	const handleTableChange: TableProps<RouteDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<RouteFieldType, RouteDataType>
				title="model / routes"
				data={data || []}
				loading={loading}
				columns={routeColumns}
				renderForm={renderrouteForm}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapRouteRecordToRouteField}
				onAdd={handleAddroute}
				onEdit={handleEditroute}
				onDelete={handleDeleteroutes}
				onSearch={handleOnSeach}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default RoutePage;
