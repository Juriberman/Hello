import { Form, Input, Select, Skeleton } from 'antd';

import type { RenderFormProps } from '@/components/GenericDataTable';
import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { stationService } from '@/services/stationService';
import { vehicleService } from '@/services/vehicleService';

import type { MetaOption, VehicleFieldType } from './vehicle.table';

const metaFethcer: FetchFunction<{
	types: MetaOption[];
	statuses: MetaOption[];
	stations: MetaOption[];
}> = async (_, signal) => {
	const getTypes = vehicleService.getVehicleTypes({ pagination: { page: 0, page_size: 100 } }, signal);
	const getStatuses = vehicleService.getVehicleStatuses(
		{ pagination: { page: 0, page_size: 100 } },
		signal,
	);
	const getCurrentStations = stationService.getStations(
		{ pagination: { page: 0, page_size: 100 } },
		signal,
	);

	const [typesResult, statusesResult, currentStationResult] = await Promise.all([
		getTypes,
		getStatuses,
		getCurrentStations,
	] as const);

	if (signal.aborted) return;

	// เช็กสถานะสำเร็จตาม ApiResponse เดิม
	if (!typesResult.success) throw new Error(typesResult.message);
	if (!statusesResult.success) throw new Error(statusesResult.message);
	if (!currentStationResult.success) throw new Error(currentStationResult.message);

	// options สำหรับ Select
	const types: MetaOption[] = typesResult.data.records.map((t) => ({
		key: t.id,
		value: t.id,
		label: t.type_name,
	}));
	const statuses: MetaOption[] = statusesResult.data.records.map((s) => ({
		key: s.id,
		value: s.id,
		label: s.type_name,
	}));
	const stations: MetaOption[] = currentStationResult.data.records.map((s) => ({
		key: s.id,
		value: s.id,
		label: s.name,
	}));

	return { data: { types, statuses, stations }, total: 0 };
};

type Props = RenderFormProps<VehicleFieldType>;

export const VehicleForm: React.FC<Props> = ({ form, onSubmit }) => {
	const { data, loading } = useGenericData(metaFethcer);

	if (loading) {
		return <Skeleton />;
	}

	return (
		<Form form={form} layout="vertical" onFinish={onSubmit} variant="filled">
			<Form.Item name="id" label="id">
				<Input disabled />
			</Form.Item>

			<Form.Item name="license_plate" label="license plate" rules={[{ required: true }]}>
				<Input autoComplete="off" />
			</Form.Item>

			<Form.Item name="model" label="model" rules={[{ required: true }]}>
				<Input autoComplete="off" />
			</Form.Item>

			<Form.Item name="type_id" label="type" rules={[{ required: true }]}>
				<Select
					options={data?.types}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>

			<Form.Item name="status_id" label="status" rules={[{ required: true }]}>
				<Select
					options={data?.statuses}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>
			<Form.Item name="current_station_id" label="current station">
				<Select
					options={data?.stations}
					showSearch
					allowClear
					placeholder="select current station"
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>
		</Form>
	);
};
