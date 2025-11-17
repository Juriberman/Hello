import { Form, Input, Select, Skeleton } from 'antd';

import type { RenderFormProps } from '@/components/GenericDataTable';
import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { feedbackService } from '@/services/feedbackService';

import type { FeedbackFieldType, MetaOption } from './feedback.table';

const metaFethcer: FetchFunction<{ types: MetaOption[]; statuses: MetaOption[] }> = async (_, signal) => {
	const getTypes = feedbackService.getFeedbackTypes({ pagination: { page: 0, page_size: 100 } }, signal);
	const getStatuses = feedbackService.getFeedbackStatuses(
		{ pagination: { page: 0, page_size: 100 } },
		signal,
	);
	const [typesResult, statusesResult] = await Promise.all([getTypes, getStatuses] as const);

	if (signal.aborted) return;
	if (!typesResult.success) throw new Error(typesResult.message);
	if (!statusesResult.success) throw new Error(statusesResult.message);

	const types: MetaOption[] = typesResult.data.records.map((t) => ({
		key: t.name,
		value: t.name,
		label: t.name,
	}));
	const statuses: MetaOption[] = statusesResult.data.records.map((s) => ({
		key: s.id,
		value: s.id,
		label: s.name,
	}));

	return { data: { types, statuses }, total: 0 };
};

type Props = RenderFormProps<FeedbackFieldType> & {
	restrictEditToStatus?: boolean;
};

export const FeedbackForm: React.FC<Props> = ({ form, onSubmit, restrictEditToStatus }) => {
	const { data, loading } = useGenericData(metaFethcer);

	if (loading) {
		return <Skeleton />;
	}

	const lock = !!restrictEditToStatus;

	return (
		<Form form={form} layout="vertical" onFinish={onSubmit}>
			<Form.Item name="id" label="id">
				<Input disabled={lock} />
			</Form.Item>
			<Form.Item name="name" label="name" rules={[{ required: true, message: 'please enter name' }]}>
				<Input disabled={lock} />
			</Form.Item>

			<Form.Item name="email" label="email" rules={[{ required: true, message: 'please enter email' }]}>
				<Input disabled={lock} />
			</Form.Item>

			<Form.Item
				name="phonenumber"
				label="phonenumber"
				rules={[{ required: true, message: 'please enter phone number' }]}
			>
				<Input disabled={lock} />
			</Form.Item>

			<Form.Item
				name="feedback_details"
				label="feedback details"
				rules={[{ required: true, message: 'please enter feedback details' }]}
			>
				<Input disabled={lock} />
			</Form.Item>

			<Form.Item
				name="booking_id"
				label="booking_id"
				rules={[{ required: true, message: 'please enter booking id' }]}
			>
				<Input disabled={lock} />
			</Form.Item>

			<Form.Item
				name="license_plate"
				label="license_plate"
				rules={[{ required: true, message: 'please enter feedback license plate' }]}
			>
				<Input disabled={lock} />
			</Form.Item>

			<Form.Item
				name="feedback_typename"
				label="feedback type"
				rules={[{ required: true, message: 'please select feedback type' }]}
			>
				<Select
					disabled={lock}
					options={data?.types}
					optionFilterProp="label"
					showSearch
					allowClear
					placeholder="Select a feedback type"
				/>
			</Form.Item>

			<Form.Item
				name="feedback_status_id"
				label="feedback status"
				rules={[{ required: true, message: 'please select status' }]}
			>
				<Select
					options={data?.statuses}
					optionFilterProp="label"
					showSearch
					allowClear
					placeholder="Select a feedback status"
				/>
			</Form.Item>
		</Form>
	);
};
