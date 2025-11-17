import { type MapRecordToField } from '@/components/GenericDataTable';
import { type FetchFunction } from '@/hooks/useGenericData';
import { userService } from '@/services/userService';

export type MetaOption = { key: React.Key; value: number; label: string };

export type UserFieldType = {
	id: number;
	email: string;
	password: string;
	roles: number[];
};

export type UserDataType = {
	key: React.Key;
	id: number;
	email: string;
	roles: MetaOption[];
	created_at: number;
	updated_at: number;
};

export const mapUserRecordToUserField: MapRecordToField<UserFieldType, UserDataType> = (record) => {
	return [
		{ name: 'id', value: record.id },
		{ name: 'email', value: record.email },
		{ name: 'roles', value: record.roles.map((e) => e.value) },
	];
};

export const userFetcher: FetchFunction<UserDataType[]> = async (option, signal) => {
	const result = await userService.getUsers(option, signal);

	if (signal.aborted) {
		return;
	}

	if (!result.success) {
		throw new Error(result.message);
	}

	const userData: UserDataType[] = result.data.records.map((e) => ({
		key: e.id,
		id: e.id,
		email: e.email,
		roles: (e.roles || []).map((r) => ({
			key: r.id,
			value: r.id,
			label: r.name,
		})),
		created_at: new Date(e.created_at).valueOf(),
		updated_at: new Date(e.updated_at).valueOf(),
	}));

	return { data: userData, total: result.data.pagination.total };
};
