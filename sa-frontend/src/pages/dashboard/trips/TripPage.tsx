import {
	CalendarOutlined,
	CheckCircleOutlined,
	CloseCircleOutlined,
	PlayCircleOutlined,
} from '@ant-design/icons';
import {
	Button,
	Card,
	Col,
	Popconfirm,
	Row,
	Space,
	type TableColumnsType,
	type TableProps,
	Tag,
} from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect, useMemo, useState } from 'react';

import GenericDataTable, { type RenderForm, createStandardColumns } from '@/components/GenericDataTable';
import type { RenderFilter } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { tripService } from '@/services/tripService';

import TripFilter from './TripFilter';
import { TripForm } from './TripForm';
import { type TripDataType, type TripFieldType, mapTripRecordToTripField, tripFetcher } from './trip.table';

const renderTripFilter: RenderFilter = (onFilter) => <TripFilter onFilter={onFilter} />;

const statusBadge: Record<string, { text: string; color?: string }> = {
	scheduled: { text: 'Scheduled' },
	in_progress: { text: 'In Progress', color: 'processing' },
	completed: { text: 'Completed', color: 'success' },
	canceled: { text: 'Canceled', color: 'error' },
};

const tripColumns = (
	onStart: (id: number) => void,
	onComplete: (id: number) => void,
	onCancel: (id: number) => void,
	busyId: number | null,
): TableColumnsType<TripDataType> => [
	{
		title: 'id',
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		width: 'max-content',
		fixed: 'left',
	},
	{
		title: 'route',
		dataIndex: 'route',
		sorter: true,
		render: (t: TripDataType['route']) => (t ? <Tag>{t.label}</Tag> : '-'),
	},
	{
		title: 'vehicle',
		dataIndex: 'vehicle',
		sorter: true,
		render: (s: TripDataType['vehicle']) => (s ? <Tag>{s.label}</Tag> : '-'),
	},
	{ title: 'driver', dataIndex: 'driver_name', sorter: true },
	{ title: 'attendant', dataIndex: 'attendant_name', minWidth: 120, sorter: true },
	{ title: 'departure timestamp', dataIndex: 'departure_timestamp', sorter: true },
	{ title: 'base price', dataIndex: 'base_price', minWidth: 100, sorter: true },
	{ title: 'seat count', dataIndex: 'seat_count', minWidth: 100, sorter: true },
	{
		title: 'status',
		dataIndex: 'status',
		sorter: true,
		render: (s: string) => <Tag color={statusBadge[s]?.color}>{statusBadge[s]?.text ?? s}</Tag>,
	},
	{
		title: 'actions',
		key: 'actions',
		fixed: 'right',
		minWidth: 64,
		render: (_, row) => (
			<Space>
				{row.status === 'scheduled' && (
					<>
						<Button type="primary" onClick={() => onStart(row.id)} loading={busyId === row.id}>
							Start
						</Button>
						<Popconfirm title="Cancel this trip?" onConfirm={() => onCancel(row.id)}>
							<Button danger>Cancel</Button>
						</Popconfirm>
					</>
				)}
				{row.status === 'in_progress' && (
					<Button type="primary" onClick={() => onComplete(row.id)} loading={busyId === row.id}>
						Complete
					</Button>
				)}
			</Space>
		),
	},
	...createStandardColumns<TripDataType>(),
];

const renderVehicleForm: RenderForm<TripFieldType> = (form, onSubmit, mode) => (
	<TripForm form={form} onSubmit={onSubmit} mode={mode} />
);

export const TripPage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();

	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(tripFetcher);

	const [busyId, setBusyId] = useState<number | null>(null);

	useEffect(() => {
		if (error) messageApi.open({ type: 'error', content: error });
	}, [error, messageApi]);

	const handleOnRefresh = () => refetch();

	//ตัวช่วยรวม try/catch
	const wrap = async (fn: () => Promise<unknown>, okMsg: string) => {
		try {
			await fn();
			messageApi.open({ type: 'success', content: okMsg });
			refetch();
		} catch (e) {
			messageApi.open({
				type: 'error',
				content: e instanceof Error ? e.message : 'an unexpected error occurred',
			});
		} finally {
			setBusyId(null);
		}
	};

	//callbacks สำหรับ action ปุ่ม
	const onStart = (id: number) => {
		setBusyId(id);
		return wrap(() => tripService.startTrip(id), 'trip started');
	};
	const onComplete = (id: number) => {
		setBusyId(id);
		return wrap(() => tripService.completeTrip(id), 'trip completed');
	};
	const onCancel = (id: number) => {
		setBusyId(id);
		return wrap(() => tripService.cancelTrip(id), 'trip canceled');
	};

	const stats = useMemo(() => {
		const rows = data ?? [];
		const total = rows.length;
		const scheduled = rows.filter((r) => r.status === 'scheduled').length;
		const inProgress = rows.filter((r) => r.status === 'in_progress').length;
		const completed = rows.filter((r) => r.status === 'completed').length;
		const canceled = rows.filter((r) => r.status === 'canceled').length;
		return { total, scheduled, inProgress, completed, canceled };
	}, [data]);

	const statTheme = {
		total: {
			gradient: 'linear-gradient(135deg, #1677e6ff 0%, #88cafaff 100%)',
			iconBg: 'rgba(255,255,255,.25)',
			iconColor: 'black',
		},
		scheduled: {
			gradient: 'linear-gradient(135deg, #E6F4FF 0%, #F3FAFF 100%)',
			iconBg: 'rgba(22,119,255,.12)',
			iconColor: '#1677ff',
		},
		in_progress: {
			gradient: 'linear-gradient(135deg, #FFF4E6 0%, #FFF9F0 100%)',
			iconBg: 'rgba(250,173,20,.15)',
			iconColor: '#faad14',
		},
		completed: {
			gradient: 'linear-gradient(135deg, #E8F9EF 0%, #F4FFF7 100%)',
			iconBg: 'rgba(82,196,26,.15)',
			iconColor: '#52c41a',
		},
		canceled: {
			gradient: 'linear-gradient(135deg, #FFEAEA 0%, #FFF6F6 100%)',
			iconBg: 'rgba(255,77,79,.15)',
			iconColor: '#ff4d4f',
		},
	} as const;

	type StatCardProps = {
		title: string;
		value: number;
		icon: React.ReactNode;
		theme: (typeof statTheme)[keyof typeof statTheme];
		highlight?: boolean; // true เฉพาะ total ใบแรก
	};

	const StatCard: React.FC<StatCardProps> = ({ title, value, icon, theme, highlight }) => (
		<Card
			bordered={false}
			bodyStyle={{ padding: highlight ? 18 : 14 }}
			style={{
				height: '100%',
				borderRadius: 16,
				background: theme.gradient,
				boxShadow: '0 6px 20px rgba(0,0,0,.06)',
			}}
		>
			<Space align="start" style={{ width: '100%', justifyContent: 'space-between' }}>
				<div>
					<div style={{ fontSize: 18, color: highlight ? 'rgba(255,255,255,.85)' : '#697386' }}>
						{title}
					</div>
					<div
						style={{
							marginTop: 2,
							fontSize: highlight ? 28 : 24,
							fontWeight: 700,
							color: highlight ? '#fff' : '#1f2937',
							lineHeight: 1,
						}}
					>
						{value}
					</div>
				</div>
				<div
					style={{
						width: 44,
						height: 44,
						display: 'grid',
						placeItems: 'center',
						borderRadius: 12,
						background: theme.iconBg,
						color: theme.iconColor,
					}}
				>
					{icon}
				</div>
			</Space>
		</Card>
	);

	const StatsBar: React.FC<{
		total: number;
		scheduled: number;
		inProgress: number;
		completed: number;
		canceled: number;
	}> = ({ total, scheduled, inProgress, completed, canceled }) => (
		<Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
			<Col xs={24} sm={12} md={6}>
				<StatCard
					title="Trips"
					value={total}
					icon={<CalendarOutlined style={{ fontSize: 22 }} />}
					theme={statTheme.total}
					highlight
				/>
			</Col>
			<Col xs={12} sm={6} md={4}>
				<StatCard
					title="Scheduled"
					value={scheduled}
					icon={<CalendarOutlined style={{ fontSize: 20 }} />}
					theme={statTheme.scheduled}
				/>
			</Col>
			<Col xs={12} sm={6} md={4}>
				<StatCard
					title="In Progress"
					value={inProgress}
					icon={<PlayCircleOutlined style={{ fontSize: 20 }} />}
					theme={statTheme.in_progress}
				/>
			</Col>
			<Col xs={12} sm={6} md={4}>
				<StatCard
					title="Completed"
					value={completed}
					icon={<CheckCircleOutlined style={{ fontSize: 20 }} />}
					theme={statTheme.completed}
				/>
			</Col>
			<Col xs={12} sm={6} md={4}>
				<StatCard
					title="Canceled"
					value={canceled}
					icon={<CloseCircleOutlined style={{ fontSize: 20 }} />}
					theme={statTheme.canceled}
				/>
			</Col>
		</Row>
	);
	const handleAddTrip = async (values: TripFieldType) => {
		try {
			const res = await tripService.createTrip({
				route_id: values.route_id,
				vehicle_id: values.vehicle_id,
				departure_timestamp: values.departure_timestamp,
				base_price: values.base_price,
				seat_count: values.seat_count,
				driver_ids: values.driver_ids,
				attendant_id: values.attendant_id,
			});
			if (!res.success) throw new Error(res.message);
			messageApi.open({ type: 'success', content: 'trip created successfully' });
			refetch();
		} catch (e) {
			messageApi.open({
				type: 'error',
				content: e instanceof Error ? e.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditTrip = async (values: TripFieldType) => {
		try {
			const res = await tripService.updateTrip(values.id, {
				route_id: values.route_id,
				vehicle_id: values.vehicle_id,
				departure_timestamp: values.departure_timestamp,
				base_price: values.base_price,
				seat_count: values.seat_count,
				driver_ids: values.driver_ids,
				attendant_id: values.attendant_id,
			});
			if (!res.success) throw new Error(res.message);
			messageApi.open({ type: 'success', content: 'trip updated successfully' });
			refetch();
		} catch (e) {
			messageApi.open({
				type: 'error',
				content: e instanceof Error ? e.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeleteTrip = async (ids: React.Key[]) => {
		const validIds = ids.map(Number).filter((id) => !isNaN(id));
		try {
			const res = await tripService.deleteTrips(validIds);
			if (!res.success) throw new Error(res.message);
			refetch();
		} catch (e) {
			messageApi.open({
				type: 'error',
				content: e instanceof Error ? e.message : 'an unexpected error occurred',
			});
		}
	};

	const handleOnSearch = (term: string) => setSearchTerm(term);

	const handleTableChange: TableProps<TripDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			{}
			<StatsBar
				total={stats.total}
				scheduled={stats.scheduled}
				inProgress={stats.inProgress}
				completed={stats.completed}
				canceled={stats.canceled}
			/>
			<GenericDataTable<TripFieldType, TripDataType>
				title="model / trips"
				data={data || []}
				loading={loading}
				columns={tripColumns(onStart, onComplete, onCancel, busyId)}
				renderForm={renderVehicleForm}
				renderFilter={renderTripFilter}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapTripRecordToTripField}
				onAdd={handleAddTrip}
				onEdit={handleEditTrip}
				onDelete={handleDeleteTrip}
				onSearch={handleOnSearch}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default TripPage;
