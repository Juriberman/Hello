import type { SelectProps } from 'antd';

export const Discount_Types = ['fixed', 'percent'] as const;
export type DiscountType = (typeof Discount_Types)[number];

export const discountType: SelectProps<DiscountType>['options'] = [
	{ value: 'fixed', label: 'Fixed (THB)' },
	{ value: 'percent', label: 'Percent (%)' },
];
export type Promotion = {
	id: number;
	created_at: string;
	updated_at: string;
	name: string;
	promotion_code: string;
	description: string;
	discount_type: DiscountType;
	discount_value: number;
	usage_limit: number | null;
	use_count: number;
	starts_at: string | null;
	ends_at: string | null;
	is_active: boolean;
};

export type CreatePromotionPayload = Omit<
	Promotion,
	'id' | 'created_at' | 'updated_at' | 'use_count' | 'is_active'
>;

export type UpdatePromotionPayload = Partial<CreatePromotionPayload>;

export type ApplyCodeResult = {
	subtotal: number;
	discount_total: number;
	final_total: number;
	promotion: Promotion;
};
