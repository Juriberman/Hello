import { Alert, Divider, Skeleton } from 'antd';

import { useBooking } from '@/hooks/useBooking';
import { useBookingNavigation } from '@/hooks/useBookingNavigation';
import type { Trip } from '@/types';
import { storage } from '@/utils/storage';

import SearchTrip from './components/SearchTrip';
import SelectTrip from './components/SelectTrip';
import { useStations } from './hooks/useStations';

const SearchPage: React.FC = () => {
	const { state: bookingState, updateSearchParams, selectTrip, manualSearch } = useBooking();
	const { goToPassengerStep } = useBookingNavigation();

	const {
		originStations,
		destinationStations,
		isLoadingOrigins,
		isLoadingDestinations,
		error: stationError,
	} = useStations();

	if (isLoadingOrigins) {
		return <Skeleton />;
	}

	const handleSelectTrip = (trip: Trip) => {
		const user = storage.getUser();
		selectTrip(trip, [{ name: user?.passenger?.name, citizenID: user?.passenger?.citizen_id }]);
		goToPassengerStep();
	};

	return (
		<div>
			{stationError && <Alert message="เกิดข้อผิดพลาด" description={stationError} type="error" />}

			<SearchTrip
				originStations={originStations}
				destinationStations={destinationStations}
				selectOriginStationValue={bookingState.searchParams.origin}
				onSelectOriginStation={(value) => updateSearchParams({ origin: value, destination: '' })}
				selectDestinationStationValue={bookingState.searchParams.destination}
				onSelectDestinationStation={(value) => updateSearchParams({ destination: value })}
				travelDate={bookingState.searchParams.date}
				onDateChange={(date) => updateSearchParams({ date })}
				passengerCount={bookingState.searchParams.passengers}
				onPassengerCountChange={(count) => updateSearchParams({ passengers: count })}
				onSearch={manualSearch}
				isSearching={bookingState.isSearching || isLoadingDestinations}
				canSearch={
					!!(
						bookingState.searchParams.origin &&
						bookingState.searchParams.destination &&
						bookingState.searchParams.date
					)
				}
			/>

			<Divider />

			<SelectTrip
				trips={bookingState.availableTrips}
				isLoading={bookingState.isSearching}
				hasSearched={bookingState.availableTrips.length > 0 || !!bookingState.searchError}
				onTripSelect={handleSelectTrip}
				searchFormData={bookingState.searchParams}
			/>
		</div>
	);
};

export default SearchPage;
