import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { staffService } from '@/services/staffService';

export type MetaOption = { key: React.Key; value: number; label: string };

export type StaffFieldType = {
	id: number;
	code: string;
	name: string;
	phone: string;
	email: string;
	position: string;
	salary: number;
	status_id: number;
};

export type StaffDataType = StaffFieldType & {
	key: React.Key;
	created_at: number;
	updated_at: number;
	status: string;
};

export const mapStaffRecordToStaffField: MapRecordToField<StaffFieldType, StaffDataType> = (record) => {
	return [
		{ name: 'id', value: record.id },
		{ name: 'code', value: record.code },
		{ name: 'name', value: record.name },
		{ name: 'phone', value: record.phone },
		{ name: 'email', value: record.email },
		{ name: 'position', value: record.position },
		{ name: 'salary', value: record.salary },
		{ name: 'status_id', value: record.status_id },
	];
};

export const staffFetcher: FetchFunction<StaffDataType[]> = async (option, signal) => {
	const res = await staffService.getStaffs(option, signal);

	if (signal?.aborted) {
		return;
	}

	if (!res.success) {
		throw new Error(res.message);
	}

	const data: StaffDataType[] = res.data.records.map((e) => ({
		key: e.id,
		id: e.id,
		code: e.code,
		name: e.name,
		phone: e.phone,
		email: e.email,
		position: e.position,
		salary: e.salary,
		status_id: e.status_id,
		status: e.status?.status || '',
		created_at: new Date(e.created_at).valueOf(),
		updated_at: new Date(e.updated_at).valueOf(),
	}));

	return { data, total: res.data.pagination.total };
};

type StaffStatusRecord = {
	id: number;
	name?: string | null;
	status?: string | null;
	display_name?: string | null;
	name_th?: string | null;
};

export const staffStatusOptionFetcher: FetchFunction<MetaOption[]> = async () => {
	const res = await staffService.getStaffStatuses({ pagination: { page: 1, page_size: 200 } });
	const items: MetaOption[] = res?.success
		? res.data.records.map((s: StaffStatusRecord) => ({
				key: s.id,
				value: s.id,
				label: s.display_name ?? s.name_th ?? s.name ?? s.status ?? `Status #${s.id}`,
			}))
		: [];
	return { data: items, total: items.length };
};
