import { type TableColumnsType, type TableProps, Tag } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, { type RenderForm, createStandardColumns } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { feedbackService } from '@/services/feedbackService';

import { FeedbackForm } from './FeedbackFrom';
import {
	type FeedbackDataType,
	type FeedbackFieldType,
	feedbackFetcher,
	mapFeedbackRecordToFeedbackField,
} from './feedback.table';

const feedbackColumns: TableColumnsType<FeedbackDataType> = [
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
		width: 80,
		fixed: 'left',
	},
	{
		title: 'email',
		dataIndex: 'email',
		sorter: true,
		width: 180,
		ellipsis: true,
	},
	{
		title: 'phonenumber',
		dataIndex: 'phonenumber',
		sorter: true,
		width: 220,
		ellipsis: true,
	},
	{
		title: 'feedback_details',
		dataIndex: 'feedback_details',
		sorter: true,
		width: 180,
		ellipsis: true,
	},
	{
		title: 'booking_id',
		dataIndex: 'booking_id',
		sorter: true,
		width: 160,
		ellipsis: true,
	},
	{
		title: 'license_plate',
		dataIndex: 'license_plate',
		sorter: true,
		width: 120,
		ellipsis: true,
	},
	{
		title: 'feedback_type',
		dataIndex: 'feedback_typename',
		sorter: true,
		width: 160,
		ellipsis: true,
		render: (type: FeedbackDataType['feedback_typename']) => <Tag>{type}</Tag>,
	},
	{
		title: 'status',
		dataIndex: 'feedback_status_name',
		sorter: true,
		width: 140,
		ellipsis: true,
		render: (status: FeedbackDataType['feedback_status_name']) => <Tag>{status}</Tag>,
	},

	...createStandardColumns<FeedbackDataType>(),
];

const FeedbackPage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();
	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(feedbackFetcher);

	useEffect(() => {
		if (error) {
			messageApi.open({ type: 'error', content: error });
		}
	}, [error, messageApi]);

	const renderFeedbackForm: RenderForm<FeedbackFieldType> = (form, onSubmit, mode) => (
		<FeedbackForm form={form} onSubmit={onSubmit} mode={mode} restrictEditToStatus={mode === 'edit'} />
	);

	const handleOnRefresh = () => {
		refetch();
	};

	const handleEditFeedback = async (values: FeedbackFieldType) => {
		try {
			const updateFeedbackResult = await feedbackService.updateFeedback(values.id, {
				feedback_status_id: values.feedback_status_id,
			} as Partial<FeedbackFieldType>);

			if (!updateFeedbackResult.success) {
				throw new Error(updateFeedbackResult.message);
			}

			messageApi.open({ type: 'success', content: 'Feedback updated successfully' });
			refetch();
			setTableParams((prev) => ({ ...prev }));
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeleteFeedback = async (ids: React.Key[]) => {
		const validIds = ids.map((ids) => Number(ids)).filter((id) => !isNaN(id));
		try {
			const result =
				validIds.length === 1
					? await feedbackService.deleteFeedback(validIds[0])
					: await feedbackService.deleteFeedbacks(validIds);
			if (!result.success) {
				throw new Error(result.message);
			}
			refetch();
			setTableParams((prev) => ({ ...prev }));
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

	const handleTableChange: TableProps<FeedbackDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<FeedbackFieldType, FeedbackDataType>
				title="model / feedback"
				data={data || []}
				loading={loading}
				columns={feedbackColumns}
				renderForm={renderFeedbackForm}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapFeedbackRecordToFeedbackField}
				onEdit={handleEditFeedback}
				onDelete={handleDeleteFeedback}
				onSearch={handleOnSeach}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default FeedbackPage;
