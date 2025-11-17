import type { GenericAbortSignal } from 'axios';

import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { baggageService } from '@/services/baggageService';
import { passengerService } from '@/services/passengerService';

export type MetaOption = { key: React.Key; value: number; label: string };

export type BaggageFieldType = {
	id: number;
	baggage_id: string;
	weight: number;
	passenger_id: number;
	trip_id: number | null;
	baggage_type_id: number;
	baggage_status_id: number;
};

export type BaggageDataType = BaggageFieldType & {
	key: React.Key;
	created_at: number;
	updated_at: number;
	// display-only fields
	passenger: string;
	type: string;
	status: string;
};

// ---- mapper (เหมือน staff: คืน {name,value}[]) ----
export const mapBaggageRecordToBaggageField: MapRecordToField<BaggageFieldType, BaggageDataType> = (
	record,
) => [
	{ name: 'id', value: record.id },
	{ name: 'baggage_id', value: record.baggage_id },
	{ name: 'weight', value: record.weight },
	{ name: 'passenger_id', value: record.passenger_id },
	{ name: 'trip_id', value: record.trip_id },
	{ name: 'baggage_type_id', value: record.baggage_type_id },
	{ name: 'baggage_status_id', value: record.baggage_status_id },
];

// -------- helpers: โหลด metadata แล้ว build map {id -> name} --------
async function buildNameMaps(signal?: GenericAbortSignal) {
	const [paxRes, typeRes, statRes] = await Promise.all([
		passengerService.getPassengers({ pagination: { page: 1, page_size: 100 } }, signal),
		baggageService.getBaggageTypes({ pagination: { page: 1, page_size: 100 } }, signal),
		baggageService.getBaggageStatuses({ pagination: { page: 1, page_size: 100 } }, signal),
	]);

	const paxMap = new Map<number, string>();
	if (paxRes.success) {
		for (const p of paxRes.data.records) {
			paxMap.set(p.id, p.name ?? `#${p.id}`);
		}
	}

	const typeMap = new Map<number, string>();
	if (typeRes.success) {
		for (const t of typeRes.data.records) {
			typeMap.set(t.id, t.name ?? t.type ?? `Type #${t.id}`);
		}
	}

	const statusMap = new Map<number, string>();
	if (statRes.success) {
		for (const s of statRes.data.records) {
			statusMap.set(s.id, s.name ?? s.status ?? `Status #${s.id}`);
		}
	}

	return { paxMap, typeMap, statusMap };
}

// -------- fetcher (สไตล์เดียวกับ staffFetcher) --------
export const baggageFetcher: FetchFunction<BaggageDataType[]> = async (option, signal) => {
	const res = await baggageService.getBaggages(option, signal);

	if (signal?.aborted) {
		return;
	}
	if (!res.success) {
		throw new Error(res.message);
	}

	// เติมชื่อจาก metadata เผื่อ backend ไม่ expand
	const { paxMap, typeMap, statusMap } = await buildNameMaps(signal);

	const data: BaggageDataType[] = res.data.records.map((e) => ({
		key: e.id,
		id: e.id,
		baggage_id: e.baggage_id,
		weight: e.weight,
		passenger_id: e.passenger_id,
		trip_id: e.trip_id,
		baggage_type_id: e.baggage_type_id,
		baggage_status_id: e.baggage_status_id,

		// display
		passenger: e.passenger?.name || paxMap.get(e.passenger_id) || String(e.passenger_id ?? ''),
		type: e.baggage_type?.name || e.baggage_type?.type || typeMap.get(e.baggage_type_id) || '',
		status: e.baggage_status?.name || e.baggage_status?.status || statusMap.get(e.baggage_status_id) || '',

		created_at: new Date(e.created_at).valueOf(),
		updated_at: new Date(e.updated_at).valueOf(),
	}));

	return { data, total: res.data.pagination.total };
};

type BaggageStatusRecord = {
	id: number;
	name?: string | null;
	status?: string | null;
};

type BaggageTypeRecord = {
	id: number;
	name?: string | null;
	type?: string | null;
};

export const baggageStatusOptionFetcher: FetchFunction<MetaOption[]> = async () => {
	const res = await baggageService.getBaggageStatuses({ pagination: { page: 1, page_size: 200 } });
	const items: MetaOption[] = res?.success
		? res.data.records.map((s: BaggageStatusRecord) => ({
				key: s.id,
				value: s.id,
				label: s.name ?? s.status ?? `Status #${s.id}`,
			}))
		: [];
	return { data: items, total: items.length };
};

export const baggageTypeOptionFetcher: FetchFunction<MetaOption[]> = async () => {
	const res = await baggageService.getBaggageTypes({ pagination: { page: 1, page_size: 200 } });
	const items: MetaOption[] = res?.success
		? res.data.records.map((t: BaggageTypeRecord) => ({
				key: t.id,
				value: t.id,
				label: t.name ?? t.type ?? `Type #${t.id}`,
			}))
		: [];
	return { data: items, total: items.length };
};
