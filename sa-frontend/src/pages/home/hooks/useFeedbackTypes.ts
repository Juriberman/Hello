import type { SelectProps } from 'antd';
import { useEffect, useState } from 'react';

import { ApiClient } from '@/services/apiClient';
import type { ApiResponse, Paginated } from '@/types';

type Item = { id: number | string; name: string };

const URL =
	ApiClient.getInstance().getBaseURL() +
	'/api/public/feedback_types?fields=id,name&limit=100&sort=name:asc';

function extractList(j: ApiResponse<Paginated<Item>>): Item[] {
	if (j.success) {
		return j.data.records;
	}

	throw new Error(j.message);
}

export function useFeedbackTypes() {
	const [options, setOptions] = useState<SelectProps['options']>([]);
	const [loading, setLoading] = useState(false);
	const [error, setError] = useState<string | null>(null);

	useEffect(() => {
		const ac = new AbortController();
		(async () => {
			try {
				setLoading(true);

				const res = await fetch(`${URL}&_=${Date.now()}`, {
					signal: ac.signal,
					cache: 'no-store',
					headers: { 'Content-Type': 'application/json' },
				});

				if (!res.ok) throw new Error(`HTTP ${res.status} ${await res.text().catch(() => '')}`);

				const json = await res.json();
				const list = extractList(json); // <<<< สำคัญ
				setOptions(list.map((i: Item) => ({ label: i.name, value: i.id })));
				console.log('[feedback_types]', list.length, 'items');
			} catch (e) {
				if (e instanceof Error && e.name !== 'AbortError') {
					setError(e.message || 'load failed');
				}
			} finally {
				setLoading(false);
			}
		})();
		return () => ac.abort();
	}, []);

	return { options, loading, error };
}
