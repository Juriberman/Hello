import { useEffect, useState } from 'react';

import { useBooking } from '@/hooks/useBooking';
import { routeService } from '@/services/routeService';
import type { Route } from '@/types';

import type { StationTree } from '../components/SearchTrip';

function transformRoutesToStationTree(routes: Route[]): StationTree[] {
	const provinceMap = new Map<string, StationTree>();

	for (const route of routes) {
		const { province, id, name } = route.destination;

		let provinceNode = provinceMap.get(province);
		if (!provinceNode) {
			provinceNode = {
				title: province,
				value: `p:${province}`,
				children: [],
			};
			provinceMap.set(province, provinceNode);
		}

		provinceNode.children.push({
			value: `s:${id}`,
			title: name,
			children: [],
		});
	}

	return Array.from(provinceMap.values()).sort((a, b) => a.title.localeCompare(b.title));
}

function buildRouteFilter(selectionValue: string): string {
	const [selectionType, argument] = selectionValue.split(':');

	if (selectionType === 'p') {
		// filter by province
		return `trips.route.origin.province = '${argument}'`;
	} else {
		// filter by specific station ID
		return `trips.route.origin_id = ${argument}`;
	}
}

export function useStations() {
	const { state: bookingState, updateSearchParams } = useBooking();

	const [stationState, setStationState] = useState(() => ({
		originStations: null as StationTree[] | null,
		destinationStations: null as StationTree[] | null,
		isLoadingOrigins: true,
		isLoadingDestinations: false,
		error: null as string | null,
	}));

	useEffect(() => {
		loadOriginStations();
	}, []);

	// load destinations when origin changes
	useEffect(() => {
		if (bookingState.searchParams.origin) {
			loadDestinationStations(bookingState.searchParams.origin);
		} else {
			// clear destinations when no origin selected
			setStationState((prev) => ({
				...prev,
				destinationStations: null,
			}));
			// clear selected destination in booking state
			if (bookingState.searchParams.destination) {
				updateSearchParams({ destination: '' });
			}
		}
		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, [bookingState.searchParams.origin]);

	const loadOriginStations = async () => {
		try {
			setStationState((prev) => ({ ...prev, isLoadingOrigins: true, error: null }));

			const result = await routeService.getRoutesForBooking({
				pagination: { page: 0, page_size: 100 },
			});

			if (result.success) {
				const stationTree = transformRoutesToStationTree(result.data.records);
				setStationState((prev) => ({
					...prev,
					originStations: stationTree,
					isLoadingOrigins: false,
				}));
			}
		} catch (error) {
			console.error('error loading origin stations', error);
			setStationState((prev) => ({
				...prev,
				isLoadingOrigins: false,
				error: 'ไม่สามารถโหลดข้อมูลสถานีต้นทางได้',
			}));
		}
	};

	const loadDestinationStations = async (originValue: string) => {
		try {
			setStationState((prev) => ({ ...prev, isLoadingDestinations: true }));

			const filter = buildRouteFilter(originValue);
			const result = await routeService.getRoutesForBooking({
				pagination: { page: 0, page_size: 100 },
				filter,
			});

			if (result.success) {
				const destinationTree = transformRoutesToStationTree(result.data.records);
				setStationState((prev) => ({
					...prev,
					destinationStations: destinationTree,
					isLoadingDestinations: false,
				}));
			}
		} catch (error) {
			console.error('error loading destination stations', error);
			setStationState((prev) => ({
				...prev,
				isLoadingDestinations: false,
				error: 'ไม่สามารถโหลดข้อมูลสถานีปลายทางได้',
			}));
		}
	};

	return {
		...stationState,
		refetchOriginStations: loadOriginStations,
		refetchDestinationStations: () => {
			if (bookingState.searchParams.origin) {
				loadDestinationStations(bookingState.searchParams.origin);
			}
		},
	};
}
