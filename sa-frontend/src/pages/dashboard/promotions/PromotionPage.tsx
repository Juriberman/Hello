import { type TableColumnsType, type TableProps, Tag } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, {
	type RenderFilter,
	type RenderForm,
	createStandardColumns,
} from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { promotionService } from '@/services/promotionService';

import PromotionFilter from './PromotionFilter';
import { PromotionForm } from './PromotionForm';
import {
	type PromotionDataType,
	type PromotionFieldType,
	mapPromotionRecordToPromotionField,
	promotionFetcher,
} from './promotion.table';

const promotionColumns: TableColumnsType<PromotionDataType> = [
	{
		title: <span className="nowrap-header">id</span>,
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		align: 'left',
	},
	{
		title: <span className="nowrap-header">name</span>,
		dataIndex: 'name',
		minWidth: 80,
		align: 'left',
		sorter: true,
	},
	{
		title: <span className="nowrap-header">code</span>,
		dataIndex: 'promotion_code',
		sorter: true,
	},
	{
		title: <span className="nowrap-header discount-header">discount</span>,
		dataIndex: 'discount_value',
		sorter: true,
		minWidth: 120,
		align: 'left',
		render: (_, r) =>
			r.discount_type === 'percent' ? `${r.discount_value}%` : `${r.discount_value.toLocaleString()}฿`,
	},
	{
		title: <span className="nowrap-header">usage</span>,
		dataIndex: 'use_count',
		sorter: true,
		minWidth: 80,
		align: 'left',
		render: (_, r) => `${r.use_count}${r.usage_limit ? ` / ${r.usage_limit}` : ''}`,
	},
	{
		title: <span className="nowrap-header">period</span>,
		dataIndex: 'starts_at',
		sorter: true,
		render: (_, r) => {
			const s = r.starts_at ? String(r.starts_at).slice(0, 10) : '—';
			const e = r.ends_at ? String(r.ends_at).slice(0, 10) : '—';
			return `${s} → ${e}`;
		},
	},
	{
		title: <span className="nowrap-header">status</span>,
		dataIndex: 'is_active',
		sorter: false,
		render: (_, r) => (r.is_active ? <Tag color="green">Active</Tag> : <Tag>Inactive</Tag>),
	},
	...createStandardColumns<PromotionDataType>(),
];

const renderPromotionForm: RenderForm<PromotionFieldType> = (form, onSubmit, mode) => (
	<PromotionForm form={form} onSubmit={onSubmit} mode={mode} />
);

const renderPromotionFilter: RenderFilter = (onFilter) => <PromotionFilter onFilter={onFilter} />;

const PromotionPage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();

	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(promotionFetcher);

	useEffect(() => {
		if (error) messageApi.open({ type: 'error', content: error });
	}, [error, messageApi]);

	const handleOnRefresh = () => refetch();

	const handleAddPromotion = async (values: PromotionFieldType) => {
		try {
			const res = await promotionService.createPromotion({
				name: values.name,
				promotion_code: values.promotion_code,
				description: values.description ?? '',
				discount_type: values.discount_type,
				discount_value: values.discount_value,
				usage_limit: values.usage_limit ?? null,
				starts_at: values.starts_at ? `${values.starts_at}T00:00:00+07:00` : null,
				ends_at: values.ends_at ? `${values.ends_at}T23:59:59+07:00` : null,
			});
			if (!res.success) throw new Error(res.message);
			messageApi.open({ type: 'success', content: 'promotion created successfully' });
			refetch();
		} catch (err) {
			console.error(err);
			messageApi.open({
				type: 'error',
				content: err instanceof Error ? err.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditPromotion = async (values: PromotionFieldType) => {
		try {
			const res = await promotionService.updatePromotion(values.id, {
				name: values.name,
				promotion_code: values.promotion_code,
				description: values.description ?? '',
				discount_type: values.discount_type,
				discount_value: values.discount_value,
				usage_limit: values.usage_limit ?? null,
				starts_at: values.starts_at ? `${values.starts_at}T00:00:00+07:00` : null,
				ends_at: values.ends_at ? `${values.ends_at}T23:59:59+07:00` : null,
			});
			if (!res.success) throw new Error(res.message);
			messageApi.open({ type: 'success', content: 'promotion updated successfully' });
			refetch();
		} catch (err) {
			console.error(err);
			messageApi.open({
				type: 'error',
				content: err instanceof Error ? err.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeletePromotions = async (ids: React.Key[]) => {
		const validIds = ids.map((x) => Number(x)).filter((id) => !isNaN(id));
		try {
			const res = await promotionService.deletePromotions(validIds);
			if (!res.success) throw new Error(res.message);
			refetch();
		} catch (err) {
			console.error(err);
			messageApi.open({
				type: 'error',
				content: err instanceof Error ? err.message : 'an unexpected error occurred',
			});
		}
	};

	const handleOnSearch = (term: string) => setSearchTerm(term);

	const handleTableChange: TableProps<PromotionDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<PromotionFieldType, PromotionDataType>
				title="model / promotions"
				data={data || []}
				loading={loading}
				columns={promotionColumns}
				renderForm={renderPromotionForm}
				renderFilter={renderPromotionFilter}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapPromotionRecordToPromotionField}
				onAdd={handleAddPromotion}
				onEdit={handleEditPromotion}
				onDelete={handleDeletePromotions}
				onSearch={handleOnSearch}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default PromotionPage;
