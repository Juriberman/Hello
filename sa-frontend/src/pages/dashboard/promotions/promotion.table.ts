import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { promotionService } from '@/services/promotionService';

export type PromotionFieldType = {
	id: number;
	name: string;
	promotion_code: string;
	description?: string;
	discount_type: 'fixed' | 'percent';
	discount_value: number;
	usage_limit?: number | null;
	starts_at?: string | null;
	ends_at?: string | null;
};

export type PromotionDataType = {
	key: React.Key;
	id: number;
	name: string;
	promotion_code: string;
	description?: string;
	discount_type: 'fixed' | 'percent';
	discount_value: number;
	usage_limit?: number | null;
	use_count: number;
	starts_at?: string | null;
	ends_at?: string | null;
	is_active: boolean;
	created_at: number;
	updated_at: number;
};

export const mapPromotionRecordToPromotionField: MapRecordToField<PromotionFieldType, PromotionDataType> = (
	r,
) => [
	{ name: 'id', value: r.id },
	{ name: 'name', value: r.name },
	{ name: 'promotion_code', value: r.promotion_code },
	{ name: 'description', value: r.description ?? '' },
	{ name: 'discount_type', value: r.discount_type },
	{ name: 'discount_value', value: r.discount_value },
	{ name: 'usage_limit', value: r.usage_limit ?? null },
	{ name: 'starts_at', value: r.starts_at ?? null },
	{ name: 'ends_at', value: r.ends_at ?? null },
];

export function computeActiveNow(starts?: string | null, ends?: string | null): boolean {
	const now = Date.now();
	if (starts) {
		const s = Date.parse(starts);
		if (!Number.isNaN(s) && now < s) return false;
	}
	if (ends) {
		const e = Date.parse(ends);
		if (!Number.isNaN(e) && now > e) return false;
	}
	return true;
}

const toDateInput = (v: unknown): string | null => {
	if (v === undefined || v === null) return null;
	if (typeof v === 'number') {
		const d = new Date(v);
		if (Number.isNaN(d.getTime())) return null;
		return d.toISOString().slice(0, 10);
	}
	return String(v).slice(0, 10);
};

const toMillis = (v: unknown): number => {
	if (v === undefined || v === null) return 0;
	if (typeof v === 'number') return v;
	const t = Date.parse(String(v));
	return Number.isNaN(t) ? 0 : t;
};

export const promotionFetcher: FetchFunction<PromotionDataType[]> = async (option, signal) => {
	const result = await promotionService.getPromotions(option, signal);
	if (signal?.aborted) return;

	if (!result?.success) {
		if (result) throw new Error(result.message);
		return;
	}

	const payload = result.data ?? result;
	const records = payload.records ?? [];
	const total: number = payload.pagination?.total ?? 0;

	const data: PromotionDataType[] = records.map((e) => ({
		key: e.id,
		id: e.id,
		name: e.name,
		promotion_code: e.promotion_code,
		description: e.description ?? '',
		discount_type: e.discount_type,
		discount_value: e.discount_value,
		usage_limit: e.usage_limit ?? null,
		use_count: e.use_count ?? 0,
		starts_at: toDateInput(e.starts_at),
		ends_at: toDateInput(e.ends_at),
		is_active: typeof e.is_active === 'boolean' ? e.is_active : computeActiveNow(e.starts_at, e.ends_at),
		created_at: toMillis(e.created_at),
		updated_at: toMillis(e.updated_at),
	}));

	return { data, total };
};
