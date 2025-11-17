import type { QueryOption } from '@/types';

export const buildUrl = (endpoint: string, params?: Record<string, unknown>): string => {
	let url = endpoint;
	if (params) {
		const searchParams = new URLSearchParams();
		Object.entries(params).forEach(([key, value]) => {
			if (value !== undefined && value !== null) {
				searchParams.append(key, String(value));
			}
		});
		const queryString = searchParams.toString();
		if (queryString) {
			url += `?${queryString}`;
		}
	}
	return url;
};

export const buildSearchParams = (option: Partial<QueryOption>): Record<string, unknown> => {
	const param: Record<string, unknown> = {};
	if (option.filter) {
		param.filter = option.filter;
	}
	if (option.orders) {
		param.order = option.orders.map((e) => `${e.direction === 'descend' ? '+' : '-'}${e.column}`).join(',');
	}
	if (option.pagination) {
		param.page = option.pagination.page;
		param.limit = option.pagination.page_size;
	}
	return param;
};
