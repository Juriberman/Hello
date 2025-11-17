import { DatePicker, Form, Input, InputNumber, Select, Skeleton } from 'antd';
import dayjs from 'dayjs';

import type { RenderFormProps } from '@/components/GenericDataTable';
import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { routeService } from '@/services/routeService';
import { staffService } from '@/services/staffService';
import { vehicleService } from '@/services/vehicleService';

import type { MetaOption, TripFieldType } from './trip.table';

const metaFethcer: FetchFunction<{
	routes: MetaOption[];
	vehicle: MetaOption[];
	driverOptions: MetaOption[];
	attendantOptions: MetaOption[];
}> = async (_, signal) => {
	const getStaff = staffService.getStaffs({ pagination: { page: 0, page_size: 100 } }, signal);
	const getRoute = routeService.getRoutes({ pagination: { page: 0, page_size: 100 } }, signal);
	const getVehicle = vehicleService.getVehicles({ pagination: { page: 0, page_size: 100 } }, signal);

	const [routeResult, vehicleResult, staffResult] = await Promise.all([
		getRoute,
		getVehicle,
		getStaff,
	] as const);

	if (signal.aborted) return;

	// เช็กสถานะสำเร็จตาม ApiResponse เดิม
	if (!routeResult.success) throw new Error(routeResult.message);
	if (!vehicleResult.success) throw new Error(vehicleResult.message);
	if (!staffResult.success) throw new Error(staffResult.message);

	type StaffOption = MetaOption & { position: string };

	// options สำหรับ Select
	const routes: MetaOption[] = routeResult.data.records.map((t) => ({
		key: t.id,
		value: t.id,
		label: t.origin.name + ' -> ' + t.destination.name,
	}));
	const vehicle: MetaOption[] = vehicleResult.data.records.map((s) => ({
		key: s.id,
		value: s.id,
		label: s.license_plate,
	}));
	const StaffOption: StaffOption[] = staffResult.data.records.map((s) => ({
		key: s.id,
		value: s.id,
		label: s.name,
		position: s.position,
	}));
	const driverOptions = StaffOption.filter((s) => s.position === 'driver');
	const attendantOptions = StaffOption.filter((s) => s.position === 'attendant');

	return { data: { routes, vehicle, StaffOption, driverOptions, attendantOptions }, total: 0 };
};

type Props = RenderFormProps<TripFieldType>;

export const TripForm: React.FC<Props> = ({ form, onSubmit }) => {
	const { data, loading } = useGenericData(metaFethcer);

	if (loading) {
		return <Skeleton />;
	}

	return (
		<Form form={form} layout="vertical" onFinish={onSubmit} variant="filled">
			<Form.Item name="id" label="id">
				<Input disabled />
			</Form.Item>
			<Form.Item name="route_id" label="route" rules={[{ required: true }]}>
				<Select
					options={data?.routes}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>
			<Form.Item name="vehicle_id" label="vehicle" rules={[{ required: true }]}>
				<Select
					options={data?.vehicle}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>
			<Form.Item name="driver_ids" label="driver" rules={[{ required: true }]}>
				<Select
					mode="multiple"
					maxCount={2}
					options={data?.driverOptions}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>
			<Form.Item name="attendant_id" label="attendant" rules={[{ required: true }]}>
				<Select
					options={data?.attendantOptions}
					showSearch
					allowClear
					filterOption={(input, option) =>
						(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
					}
				/>
			</Form.Item>
			<Form.Item name="departure_timestamp" label="departure timestamp" rules={[{ required: true }]}>
				<DatePicker
					style={{ width: '100%' }}
					showTime={{
						format: 'hh:mm A',
						use12Hours: true,
					}}
					format="YYYY-MM-DD hh:mm A"
					disabledDate={(current) => current && current < dayjs().startOf('day')}
				/>
			</Form.Item>
			<Form.Item name="base_price" label="base price" rules={[{ required: true }]}>
				<InputNumber type="number" min={0} step={0.01} style={{ width: '100%' }} />
			</Form.Item>
			<Form.Item name="seat_count" label="seat count" rules={[{ required: true }]}>
				<InputNumber type="number" min={1} step={1} style={{ width: '100%' }} />
			</Form.Item>
		</Form>
	);
};
