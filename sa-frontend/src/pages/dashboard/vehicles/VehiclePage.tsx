import { CarOutlined, CheckCircleOutlined, CloseCircleOutlined, ToolOutlined } from '@ant-design/icons';
import { Card, Col, Row, Space, type TableColumnsType, type TableProps, Tag } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect, useMemo } from 'react';

import GenericDataTable, { type RenderForm, createStandardColumns } from '@/components/GenericDataTable';
import type { RenderFilter } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { vehicleService } from '@/services/vehicleService';

import VehicleFilter from './VehicleFilter';
import { VehicleForm } from './VehicleForm';
import {
	type VehicleDataType,
	type VehicleFieldType,
	mapVehicleRecordToVehicleField,
	vehicleFetcher,
} from './vehicle.table';

const renderVehicleFilter: RenderFilter = (onFilter) => <VehicleFilter onFilter={onFilter} />;

// helper แปลงสถานะให้เทียบง่าย
const normalize = (s?: string) => (s ?? '').toLowerCase().replace(/\s|-/g, '');

// mapping สี/ข้อความของ status (ใช้ใน Table)
const vehicleStatusColor: Record<string, { text: string; color: string }> = {
	available: { text: 'Available', color: 'green' },
	inservice: { text: 'In Service', color: 'gold' },
	outofservice: { text: 'Out of Service', color: 'red' },
	undermaintenance: { text: 'Under Maintenance', color: 'red' },
};

// columns ของตาราง
const vehicleColumns: TableColumnsType<VehicleDataType> = [
	{ title: 'id', dataIndex: 'id', sorter: true, width: 72, fixed: 'left' },
	{ title: 'license plate', dataIndex: 'license_plate', sorter: true },
	{ title: 'model', dataIndex: 'model', sorter: true },
	{
		title: 'type',
		dataIndex: 'type',
		sorter: true,
		render: (t: VehicleDataType['type']) => (t ? <Tag>{t.label}</Tag> : '—'),
	},
	{
		title: 'status',
		dataIndex: 'status',
		sorter: true,
		render: (s: VehicleDataType['status']) => {
			if (!s) return '—';
			const key = normalize(s.label);
			const m = vehicleStatusColor[key];
			return <Tag color={m?.color}>{m?.text ?? s.label}</Tag>;
		},
	},
	{
		title: 'current station',
		dataIndex: 'current_station_name',
		render: (name?: string | null) => name ?? '—',
	},
	...createStandardColumns<VehicleDataType>(),
];

const renderVehicleForm: RenderForm<VehicleFieldType> = (form, onSubmit, mode) => (
	<VehicleForm form={form} onSubmit={onSubmit} mode={mode} />
);

// theme สำหรับ StatCard
const vehicleStatTheme = {
	total: {
		gradient: 'linear-gradient(135deg, #1677e6ff 0%, #88cafaff 100%)',
		iconBg: 'rgba(255,255,255,.25)',
		iconColor: 'black',
	},
	available: {
		gradient: 'linear-gradient(135deg, #E8F9EF 0%, #F4FFF7 100%)',
		iconBg: 'rgba(82,196,26,.15)',
		iconColor: '#52c41a',
	},
	inservice: {
		gradient: 'linear-gradient(135deg, #FFF4E6 0%, #FFF9F0 100%)',
		iconBg: 'rgba(250,173,20,.15)',
		iconColor: '#faad14',
	},
	outofservice: {
		gradient: 'linear-gradient(135deg, #FFEAEA 0%, #FFF6F6 100%)',
		iconBg: 'rgba(255,77,79,.15)',
		iconColor: '#ff4d4f',
	},
	undermaintenance: {
		gradient: 'linear-gradient(135deg, #E6F4FF 0%, #F3FAFF 100%)',
		iconBg: 'rgba(22,119,255,.12)',
		iconColor: '#1677ff',
	},
} as const;

type StatCardProps = {
	title: string;
	value: number;
	icon: React.ReactNode;
	theme: (typeof vehicleStatTheme)[keyof typeof vehicleStatTheme];
	highlight?: boolean;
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
				<div
					style={{
						fontSize: 18,
						color: highlight ? 'rgba(255,255,255,.85)' : '#697386',
					}}
				>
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

const VehicleStatsBar: React.FC<{
	total: number;
	available: number;
	inService: number;
	underMaint: number;
	outOfService: number;
}> = ({ total, available, inService, underMaint, outOfService }) => (
	<Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
		<Col xs={24} sm={12} md={6}>
			<StatCard
				title="Vehicles"
				value={total}
				icon={<CarOutlined style={{ fontSize: 22 }} />}
				theme={vehicleStatTheme.total}
				highlight
			/>
		</Col>
		<Col xs={12} sm={6} md={4}>
			<StatCard
				title="Available"
				value={available}
				icon={<CheckCircleOutlined style={{ fontSize: 20 }} />}
				theme={vehicleStatTheme.available}
			/>
		</Col>
		<Col xs={12} sm={6} md={4}>
			<StatCard
				title="In Service"
				value={inService}
				icon={<CarOutlined style={{ fontSize: 20 }} />}
				theme={vehicleStatTheme.inservice}
			/>
		</Col>
		<Col xs={12} sm={6} md={5}>
			<StatCard
				title="Under Maintenance"
				value={underMaint}
				icon={<ToolOutlined style={{ fontSize: 20 }} />}
				theme={vehicleStatTheme.undermaintenance}
			/>
		</Col>
		<Col xs={12} sm={6} md={5}>
			<StatCard
				title="Out of Service"
				value={outOfService}
				icon={<CloseCircleOutlined style={{ fontSize: 20 }} />}
				theme={vehicleStatTheme.outofservice}
			/>
		</Col>
	</Row>
);

const VehiclePage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();
	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(vehicleFetcher);

	useEffect(() => {
		if (error) messageApi.open({ type: 'error', content: error });
	}, [error, messageApi]);

	// สรุป stats
	const stats = useMemo(() => {
		const rows = data ?? [];
		const total = rows.length;
		const by = (key: string) => rows.filter((r) => normalize(r.status?.label) === key).length;
		return {
			total,
			available: by('available'),
			inService: by('inservice'),
			underMaint: by('undermaintenance'),
			outOfService: by('outofservice'),
		};
	}, [data]);

	const handleOnRefresh = () => refetch();

	const handleAddVehicle = async (values: VehicleFieldType) => {
		try {
			const res = await vehicleService.createVehicle({
				license_plate: values.license_plate,
				model: values.model,
				type_id: values.type_id,
				status_id: values.status_id,
				current_station_id: values.current_station_id ?? null,
			});
			if (!res.success) throw new Error(res.message);
			messageApi.open({
				type: 'success',
				content: 'vehicle created successfully',
			});
			refetch();
		} catch (e) {
			messageApi.open({
				type: 'error',
				content: e instanceof Error ? e.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditVehicle = async (values: VehicleFieldType) => {
		try {
			const res = await vehicleService.updateVehicle(values.id, {
				license_plate: values.license_plate,
				model: values.model,
				type_id: values.type_id,
				status_id: values.status_id,
				current_station_id: values.current_station_id ?? null,
			});
			if (!res.success) throw new Error(res.message);
			messageApi.open({
				type: 'success',
				content: 'vehicle updated successfully',
			});
			refetch();
		} catch (e) {
			messageApi.open({
				type: 'error',
				content: e instanceof Error ? e.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeleteVehicles = async (ids: React.Key[]) => {
		const validIds = ids.map(Number).filter((id) => !isNaN(id));
		try {
			const res = await vehicleService.deleteVehicles(validIds);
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

	const handleTableChange: TableProps<VehicleDataType>['onChange'] = (pagination, _filters, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}

			{/* StatsBar */}
			<VehicleStatsBar
				total={stats.total}
				available={stats.available}
				inService={stats.inService}
				underMaint={stats.underMaint}
				outOfService={stats.outOfService}
			/>
			<GenericDataTable<VehicleFieldType, VehicleDataType>
				title="model / vehicles"
				data={data || []}
				loading={loading}
				columns={vehicleColumns}
				renderForm={renderVehicleForm}
				renderFilter={renderVehicleFilter}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapVehicleRecordToVehicleField}
				onAdd={handleAddVehicle}
				onEdit={handleEditVehicle}
				onDelete={handleDeleteVehicles}
				onSearch={handleOnSearch}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default VehiclePage;
