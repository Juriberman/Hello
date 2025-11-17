import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import { useBooking } from '@/hooks/useBooking';
import { useBookingNavigation } from '@/hooks/useBookingNavigation';

import SearchTrip from '../booking/SearchPage/components/SearchTrip';
import { useStations } from '../booking/SearchPage/hooks/useStations';
import { FeatureSection } from './components/FeatureSection';
import HeroSection from './components/HeroSection';

const HomePage: React.FC = () => {
	const [messageApi, messageCtx] = useMessage();
	const { state: bookingState, updateSearchParams, manualSearch } = useBooking();
	const { goToSearchStep } = useBookingNavigation();

	const { originStations, destinationStations, isLoadingDestinations, error: stationError } = useStations();

	const handleOnSearch = () => {
		manualSearch();
		goToSearchStep();
	};

	useEffect(() => {
		if (stationError) {
			messageApi.open({ type: 'error', content: stationError });
		}
	}, [messageApi, stationError]);

	return (
		<>
			{messageCtx}
			<HeroSection>
				<div style={{ maxWidth: 960, marginInline: 'auto' }}>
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
						onSearch={handleOnSearch}
						isSearching={bookingState.isSearching || isLoadingDestinations}
						canSearch={
							!!(
								bookingState.searchParams.origin &&
								bookingState.searchParams.destination &&
								bookingState.searchParams.date
							)
						}
					/>
				</div>
			</HeroSection>

			<FeatureSection />
		</>
	);
};

export default HomePage;
