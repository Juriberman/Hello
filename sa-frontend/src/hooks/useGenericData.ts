import { useCallback, useEffect, useState } from 'react';

import type { QueryOption } from '@/types';
import { type TableParams, toQueryOption } from '@/utils/tableParams';

export type FetchFunction<T> = (
	option: QueryOption,
	signal: AbortSignal,
) => Promise<{ data: T; total: number } | undefined>;

export const useGenericData = <T>(fetchFunction: FetchFunction<T>) => {
	const [data, setData] = useState<T>();
	const [loading, setLoading] = useState(false);
	const [error, setError] = useState<string | null>(null);
	const [searchTerm, setSearchTerm] = useState('');
	const [tableParams, setTableParams] = useState<TableParams>({
		pagination: { current: 1, pageSize: 10 },
	});

	const fetchData = useCallback(async () => {
		setLoading(true);
		setError(null);
		const abortController = new AbortController();

		try {
			const queryOption = toQueryOption(tableParams, searchTerm);
			const result = await fetchFunction(queryOption, abortController.signal);

			if (!result || abortController.signal.aborted) {
				return;
			}

			setData(result.data);
			setTableParams((prev) => ({
				...prev,
				pagination: {
					...prev.pagination,
					total: result.total,
				},
			}));
		} catch (err) {
			if (!abortController.signal.aborted) {
				setError(err instanceof Error ? err.message : 'an unexpected error occurred');
			}
		} finally {
			setLoading(false);
		}

		return () => abortController.abort();

		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, [
		fetchFunction,
		searchTerm,
		tableParams.pagination?.current,
		tableParams.pagination?.pageSize,
		tableParams.sortOrder,
		tableParams.sortField,
	]);

	useEffect(() => {
		let cleanup: (() => void) | undefined;

		fetchData().then((cleanupFn) => {
			cleanup = cleanupFn;
		});

		return () => cleanup?.();
	}, [fetchData]);

	return {
		data,
		loading,
		error,
		searchTerm,
		tableParams,
		refetch: fetchData,
		setSearchTerm,
		setTableParams,
	};
};
