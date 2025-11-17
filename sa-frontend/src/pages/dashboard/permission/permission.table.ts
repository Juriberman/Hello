import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { permissionService } from '@/services/permissionService';

export type PermissionFieldType = {
	id: number;
	name: string;
	resource: string;
	action: string;
	description: string;
};

export type PermissionDataType = {
	key: React.Key;
	id: number;
	name: string;
	resource: string;
	action: string;
	description: string;
	created_at: number;
	updated_at: number;
};

export const mapRecordToField: MapRecordToField<PermissionFieldType, PermissionDataType> = (record) => {
	return [
		{ name: 'id', value: record.id },
		{ name: 'name', value: record.name },
		{ name: 'resource', value: record.resource },
		{ name: 'action', value: record.action },
		{ name: 'description', value: record.description },
	];
};

export const permissionFetcher: FetchFunction<PermissionDataType[]> = async (option, signal) => {
	const result = await permissionService.getPermissions(option, signal);

	if (signal.aborted) {
		return;
	}

	if (!result.success) {
		throw new Error(result.message);
	}

	const permissionData: PermissionDataType[] = result.data.records.map((e) => ({
		key: e.id,
		id: e.id,
		name: e.name,
		resource: e.resource,
		action: e.action,
		description: e.description,
		created_at: new Date(e.created_at).valueOf(),
		updated_at: new Date(e.updated_at).valueOf(),
	}));

	return { data: permissionData, total: result.data.pagination.total };
};
