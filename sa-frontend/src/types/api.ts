export type ApiResponse<T> =
	| { data: T; message: string; success: true }
	| {
			error: string | null;
			message: string;
			success: false;
	  };

export type QueryOption = {
	filter: string;
	orders: {
		direction: 'descend' | 'ascend';
		column: string;
	}[];
	pagination: {
		page: number;
		page_size: number;
	};
};

export type Paginated<T> = {
	records: T[];
	pagination: Pagination;
};

export type Pagination = {
	limit: number;
	page: number;
	total: number;
	total_page: number;
};
