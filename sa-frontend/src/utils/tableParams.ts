import { type GetProp, type TableProps } from 'antd';
import type { SorterResult } from 'antd/es/table/interface';

import type { QueryOption } from '@/types';

export type TablePaginationConfig = Exclude<GetProp<TableProps, 'pagination'>, boolean>;

export type TableParams = {
	pagination?: TablePaginationConfig;
	sortField?: SorterResult['field'];
	sortOrder?: SorterResult['order'];
};

export const toQueryOption = (tableParams: TableParams, filter = ''): QueryOption => {
	const page = tableParams.pagination?.current || 1;
	const pageSize = tableParams.pagination?.pageSize || 10;
	const pagination = { page: page, page_size: pageSize };
	const orders = [];

	if (tableParams.sortField && tableParams.sortOrder) {
		orders.push({
			direction: tableParams.sortOrder,
			column: tableParams.sortField as string,
		});
	}

	return { filter, pagination, orders };
};
