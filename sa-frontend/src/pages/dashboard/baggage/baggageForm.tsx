import { Form, Input, InputNumber, Select, Skeleton } from 'antd';

import type { RenderFormProps } from '@/components/GenericDataTable';
import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { baggageService } from '@/services/baggageService';
import { passengerService } from '@/services/passengerService';
import { tripService } from '@/services/tripService';
import type { Trip } from '@/types';

import type { BaggageFieldType, MetaOption } from './baggage.table';

type Props = RenderFormProps<BaggageFieldType>;

// ---------- option fetchers ----------
const typeOptionFetcher: FetchFunction<MetaOption[]> = async (_, signal) => {
	const r = await baggageService.getBaggageTypes({ pagination: { page: 0, page_size: 100 } }, signal);
	if (signal?.aborted) return;
	if (!r.success) throw new Error(r.message);
	const data = r.data.records.map((e) => ({
		key: e.id,
		value: e.id,
		label: e.name ?? e.type ?? e.Type ?? `Type #${e.id}`,
	}));
	return { data, total: r.data.pagination.total };
};

const statusOptionFetcher: FetchFunction<MetaOption[]> = async (_, signal) => {
	const r = await baggageService.getBaggageStatuses({ pagination: { page: 0, page_size: 100 } }, signal);
	if (signal?.aborted) return;
	if (!r.success) throw new Error(r.message);
	const data = r.data.records.map((e) => ({
		key: e.id,
		value: e.id,
		label: e.name ?? e.status ?? e.Status ?? `Status #${e.id}`,
	}));
	return { data, total: r.data.pagination.total };
};

const passengerOptionFetcher: FetchFunction<MetaOption[]> = async (_, signal) => {
	const r = await passengerService.getPassengers({ pagination: { page: 1, page_size: 100 } }, signal);
	if (signal?.aborted) return;
	if (!r.success) throw new Error(r.message);
	const data = r.data.records.map((p) => ({
		key: p.id,
		value: p.id,
		label: p.name ?? `Passenger #${p.id}`,
	}));
	return { data, total: r.data.pagination.total };
};

// ---------- helper + tripOptionFetcher (ตามที่ขอ) ----------
const formatTripLabel = (t: Trip) => {
	const id = `#${t.id}`;
	const origin = t.route?.origin?.name ?? '';
	const dest = t.route?.destination?.name ?? '';
	const when = t.departure_timestamp ? new Date(t.departure_timestamp).toLocaleString() : '';
	const vehicle = t.vehicle?.license_plate ?? '';
	const route = origin && dest ? `${origin} → ${dest}` : '';
	return [id, route, when, vehicle].filter(Boolean).join(' • ');
};

const tripOptionFetcher: FetchFunction<MetaOption[]> = async (_, signal) => {
	const r = await tripService.getTrips({ pagination: { page: 1, page_size: 100 } }, signal);
	if (signal?.aborted) return;
	if (!r.success) throw new Error(r.message);
	const data = r.data.records.map((t) => ({
		key: t.id,
		value: t.id,
		label: formatTripLabel(t),
	}));
	return { data, total: r.data.pagination.total };
};

export const BaggageForm: React.FC<Props> = ({ form, onSubmit }) => {
	const { data: typeOptions, loading: typeLoading } = useGenericData(typeOptionFetcher);
	const { data: statusOptions, loading: statusLoading } = useGenericData(statusOptionFetcher);
	const { data: passengerOptions, loading: paxLoading } = useGenericData(passengerOptionFetcher);
	const { data: tripOptions, loading: tripLoading } = useGenericData(tripOptionFetcher);

	if (typeLoading || statusLoading || paxLoading || tripLoading) return <Skeleton />;

	return (
		<Form form={form} layout="vertical" onFinish={onSubmit}>
			<Form.Item name="id" label="id">
				<Input disabled />
			</Form.Item>

			<Form.Item
				name="baggage_id"
				label="baggage_id"
				rules={[{ required: true, message: 'please enter baggage id' }]}
			>
				<Input placeholder="e.g., BG001" maxLength={50} />
			</Form.Item>

			<Form.Item
				name="weight"
				label="weight (kg)"
				rules={[{ required: true, message: 'please enter weight' }]}
			>
				<InputNumber min={0} step={0.01} style={{ width: '100%' }} />
			</Form.Item>

			<Form.Item
				name="passenger_id"
				label="passenger"
				rules={[{ required: true, message: 'please select passenger' }]}
			>
				<Select
					showSearch
					allowClear
					options={passengerOptions}
					placeholder="Select passenger"
					filterOption={(i, o) => (o?.label ?? '').toLowerCase().includes(i.toLowerCase())}
				/>
			</Form.Item>

			<Form.Item name="trip_id" label="trip (optional)">
				<Select
					showSearch
					allowClear
					optionFilterProp="label" // ค้นจาก label ที่เราสร้าง
					options={tripOptions}
					placeholder="Select trip (optional)"
				/>
			</Form.Item>

			<Form.Item
				name="baggage_type_id"
				label="type"
				rules={[{ required: true, message: 'please select type' }]}
			>
				<Select
					allowClear
					options={typeOptions}
					placeholder="Select type"
					filterOption={(i, o) => (o?.label ?? '').toLowerCase().includes(i.toLowerCase())}
				/>
			</Form.Item>

			<Form.Item
				name="baggage_status_id"
				label="status"
				rules={[{ required: true, message: 'please select status' }]}
			>
				<Select
					allowClear
					options={statusOptions}
					placeholder="Select status"
					filterOption={(i, o) => (o?.label ?? '').toLowerCase().includes(i.toLowerCase())}
				/>
			</Form.Item>
		</Form>
	);
};
