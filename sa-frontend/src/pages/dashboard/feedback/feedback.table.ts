import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { feedbackService } from '@/services/feedbackService';

export type MetaOption = { key: React.Key; value: string | number; label: string };

export type FeedbackFieldType = {
	id: number;
	name: string;
	email: string;
	phonenumber: string;
	feedback_details: string;
	booking_id: number;
	license_plate: string;
	feedback_typename: string;
	feedback_status_id: number;
};

export type FeedbackDataType = {
	key: React.Key;
	id: number;
	created_at: number;
	updated_at: number;

	name: string;
	email: string;
	phonenumber: string;
	feedback_details: string;
	booking_id: number;
	license_plate: string;
	feedback_typename: string;
	feedback_status_id: number;
	feedback_status_name: string;
};
export const mapFeedbackRecordToFeedbackField: MapRecordToField<FeedbackFieldType, FeedbackDataType> = (
	record,
) => {
	return [
		{ name: 'id', value: record.id },
		{ name: 'name', value: record.name },
		{ name: 'email', value: record.email },
		{ name: 'phonenumber', value: record.phonenumber },
		{ name: 'feedback_details', value: record.feedback_details },
		{ name: 'booking_id', value: record.booking_id },
		{ name: 'license_plate', value: record.license_plate },
		{ name: 'feedback_typename', value: record.feedback_typename },
		{
			name: 'feedback_status_id',
			value: record.feedback_status_id ? Number(record.feedback_status_id) : undefined,
		},
	];
};

export const feedbackFetcher: FetchFunction<FeedbackDataType[]> = async (option, signal) => {
	const [result, statusRes] = await Promise.all([
		feedbackService.getFeedbacks(option, signal),
		feedbackService.getFeedbackStatuses({ pagination: { page: 0, page_size: 100 } }, signal),
	]);

	if (signal.aborted) return;
	if (!result.success) throw new Error(result.message);
	if (!statusRes.success) throw new Error(statusRes.message);

	const statusMap = new Map<number, string>(statusRes.data.records.map((s) => [Number(s.id), s.name]));
	const defaultNewName = statusRes.data.records.find((s) => s.name === 'ใหม่')?.name ?? '';

	const data: FeedbackDataType[] = result.data.records.map((e) => {
		const id = Number(e.feedback_status_id ?? 0);
		const statusName = statusMap.get(id) ?? (id === 0 ? defaultNewName : '');

		return {
			key: e.id,
			id: e.id,
			name: e.name,
			phonenumber: e.phonenumber,
			email: e.email,
			feedback_details: e.feedback_details,
			booking_id: e.booking_id,
			license_plate: e.license_plate,
			feedback_typename: e.feedback_typename,
			feedback_status_id: id,
			feedback_status_name: statusName,
			created_at: new Date(e.created_at).valueOf(),
			updated_at: new Date(e.updated_at).valueOf(),
		};
	});

	return { data, total: result.data.pagination.total };
};
