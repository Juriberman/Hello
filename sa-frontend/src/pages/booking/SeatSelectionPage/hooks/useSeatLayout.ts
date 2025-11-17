import { useCallback, useEffect, useMemo, useState } from 'react';

import { tripService } from '@/services/tripService';
import type { SeatLayout, SeatSlot } from '@/types';

export const useSeatLayout = (tripId?: number) => {
	const [seatLayout, setSeatLayout] = useState<SeatLayout>();
	const [loading, setLoading] = useState(false);
	const [error, setError] = useState<string | null>(null);

	const fetchData = useCallback(async () => {
		if (!tripId) return;

		setLoading(true);
		setError(null);
		const abortController = new AbortController();

		try {
			const result = await tripService.getSeatLayoutForBooking(tripId);
			if (!result.success) {
				throw new Error(result.message);
			}
			setSeatLayout(result.data);
		} catch (err) {
			if (!abortController.signal.aborted) {
				setError(err instanceof Error ? err.message : 'an unexpected error occurred');
			}
		} finally {
			setLoading(false);
		}

		return () => abortController.abort();
	}, [tripId]);

	useEffect(() => {
		let cleanup: (() => void) | undefined;

		fetchData().then((cleanupFn) => {
			cleanup = cleanupFn;
		});

		return () => cleanup?.();
	}, [fetchData]);

	const seatSlotById = useMemo(() => {
		const slotByID = new Map<number, SeatSlot>();

		for (const row of seatLayout?.layout || []) {
			for (const slot of row.slots) {
				if (slot.type === 'space') continue;
				slotByID.set(slot.id, slot);
			}
		}

		return slotByID;
	}, [seatLayout]);

	return {
		seatLayout,
		seatSlotById,
		loading,
		error,
		refetch: fetchData,
	};
};
