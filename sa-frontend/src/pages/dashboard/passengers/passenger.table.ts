import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { passengerService } from '@/services/passengerService';
import { userService } from '@/services/userService';

export type MetaOption = { key: React.Key; value: number; label: string };

export type PassengerFieldType = {
	id: number;
	name: string;
	phone: string;
	status_id: number;
	user_id: number;
	citizen_id: string;
};

export type PassengerDataType = {
	key: React.Key;
	id: number;
	name: string;
	phone: string;
	citizen_id: string;
	user: MetaOption | null;
	status: MetaOption;
	created_at: number;
	updated_at: number;
};

export const mapPassengerRecordToPassengerField: MapRecordToField<PassengerFieldType, PassengerDataType> = (
	record,
) => {
	return [
		{ name: 'id', value: record.id },
		{ name: 'name', value: record.name },
		{ name: 'phone', value: record.phone },
		{ name: 'citizen_id', value: record.citizen_id },
		{ name: 'user_id', value: record.user },
		{ name: 'status_id', value: record.status.value },
	];
};

export const passengerFetcher: FetchFunction<PassengerDataType[]> = async (option, signal) => {
	const result = await passengerService.getPassengers(option, signal);

	if (signal.aborted) {
		return;
	}
	if (!result.success) {
		throw new Error(result.message);
	}

	const passengers: PassengerDataType[] = result.data.records.map((e) => ({
		key: e.id,
		id: e.id,
		name: e.name,
		phone: e.phone,
		citizen_id: e.citizen_id,
		user: e.user ? { key: e.user.id, value: e.user.id, label: e.user.email } : null,
		status: { key: e.status.id, value: e.status.id, label: e.status.name },
		created_at: new Date(e.created_at).valueOf(),
		updated_at: new Date(e.updated_at).valueOf(),
	}));

	return { data: passengers, total: result.data.pagination.total };
};

export const passengerMetaOptionFetcher: FetchFunction<{
	statuses: MetaOption[];
	users: MetaOption[];
}> = async (_, signal) => {
	const getStatues = passengerService.getPassengerStatuses(
		{ pagination: { page: 0, page_size: 100 } },
		signal,
	);
	const getUsers = userService.getUsers({ pagination: { page: 0, page_size: 100 } }, signal);

	const [statusesResult, usersResult] = await Promise.all([getStatues, getUsers]);

	if (signal.aborted) {
		return;
	}

	if (!statusesResult.success) {
		throw new Error(statusesResult.message);
	}

	if (!usersResult.success) {
		throw new Error(usersResult.message);
	}

	const statuses: MetaOption[] = statusesResult.data.records.map((r) => ({
		key: r.id,
		value: r.id,
		label: r.name,
	}));

	const users: MetaOption[] = usersResult.data.records.map((r) => ({
		key: r.id,
		value: r.id,
		label: r.email,
	}));

	return { data: { statuses, users }, total: statusesResult.data.pagination.total };
};
