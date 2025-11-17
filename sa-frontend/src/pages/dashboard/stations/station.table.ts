import { type MapRecordToField } from '@/components/GenericDataTable';
import { type FetchFunction } from '@/hooks/useGenericData';
import { stationService } from '@/services/stationService';

export type StationFieldType = {
	id: number;
	name: string;
	province: string;
};

export type StationDataType = {
	key: React.Key;
	id: number;
	created_at: number;
	updated_at: number;

	name: string;
	province: string;
};

export const mapStationRecordToStationField: MapRecordToField<StationFieldType, StationDataType> = (
	record,
) => {
	return [
		{ name: 'id', value: record.id },
		{ name: 'name', value: record.name },
		{ name: 'province', value: record.province },
	];
};

export const stationFetcher: FetchFunction<StationDataType[]> = async (option, signal) => {
	const result = await stationService.getStations(option, signal);

	if (signal.aborted) {
		return;
	}

	if (!result.success) {
		throw new Error(result.message);
	}

	const data: StationDataType[] = result.data.records.map((e) => ({
		key: e.id,
		id: e.id,
		province: e.province,
		name: e.name,
		created_at: new Date(e.created_at).valueOf(),
		updated_at: new Date(e.updated_at).valueOf(),
	}));

	return { data, total: result.data.pagination.total };
};
