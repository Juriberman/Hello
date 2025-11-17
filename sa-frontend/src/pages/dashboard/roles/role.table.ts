import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { roleService } from '@/services/roleService';

export type MetaOption = { key: React.Key; value: number; label: string };

export type RoleFiledType = {
	id: number;
	name: string;
	description: string;
	permissions: number[];
};

export type RoleDataType = {
	key: React.Key;
	id: number;
	name: string;
	description: string;
	permissions: MetaOption[];
	created_at: number;
	updated_at: number;
};

export const mapRoleRecordToRoleField: MapRecordToField<RoleFiledType, RoleDataType> = (record) => {
	return [
		{ name: 'id', value: record.id },
		{ name: 'name', value: record.name },
		{ name: 'description', value: record.description },
		{ name: 'permissions', value: record.permissions.map((e) => e.value) },
	];
};

export const roleFetcher: FetchFunction<RoleDataType[]> = async (option, signal) => {
	const result = await roleService.getRoles(option, signal);

	if (signal.aborted) {
		return;
	}

	if (!result.success) {
		throw new Error(result.message);
	}

	const roleData: RoleDataType[] = result.data.records.map((e) => ({
		key: e.id,
		id: e.id,
		name: e.name,
		description: e.description,
		permissions: (e.permissions || []).map((p) => ({
			key: p.id,
			value: p.id,
			label: p.name,
		})),
		created_at: new Date(e.created_at).valueOf(),
		updated_at: new Date(e.updated_at).valueOf(),
	}));

	return { data: roleData, total: result.data.pagination.total };
};
