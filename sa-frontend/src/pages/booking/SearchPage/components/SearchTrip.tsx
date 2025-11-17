import { SearchOutlined } from '@ant-design/icons';
import { Button, Card, Col, DatePicker, Form, InputNumber, Row, TreeSelect } from 'antd';
import dayjs from 'dayjs';
import type { Dayjs } from 'dayjs';

export type StationTree = {
	title: string;
	value: string;
	children: StationTree[];
};

type SearchTripProps = {
	// station selection props
	originStations: StationTree[] | null;
	selectOriginStationValue: string;
	onSelectOriginStation: (value: string) => void;
	destinationStations: StationTree[] | null;
	selectDestinationStationValue: string;
	onSelectDestinationStation: (value: string) => void;

	// search form props
	travelDate: string;
	onDateChange: (date: string) => void;
	passengerCount: number;
	onPassengerCountChange: (count: number) => void;

	// search action props
	onSearch: () => void;
	isSearching: boolean;
	canSearch: boolean;
};

const SearchTrip: React.FC<SearchTripProps> = ({
	originStations,
	selectOriginStationValue,
	onSelectOriginStation,
	destinationStations,
	selectDestinationStationValue,
	onSelectDestinationStation,
	travelDate,
	onDateChange,
	passengerCount,
	onPassengerCountChange,
	onSearch,
	isSearching,
	canSearch,
}) => {
	const handleDateChange = (date: Dayjs | null) => {
		if (date) {
			onDateChange(date.format('YYYY-MM-DD'));
		} else {
			onDateChange('');
		}
	};

	const disabledDate = (current: Dayjs) => {
		// disable dates before today
		return current && current < dayjs().startOf('day');
	};

	return (
		<Card>
			<Form layout="vertical">
				<Row gutter={[24, 0]}>
					<Col xs={24} md={12} lg={12} xl={12}>
						<Form.Item label="ต้นทาง">
							<TreeSelect
								value={selectOriginStationValue}
								size="large"
								treeNodeFilterProp="title"
								showSearch
								onSelect={(v) => onSelectOriginStation(v)}
								treeData={originStations || []}
								allowClear
							/>
						</Form.Item>
					</Col>

					<Col xs={24} md={12} lg={12} xl={12}>
						<Form.Item label="ปลายทาง">
							<TreeSelect
								value={selectDestinationStationValue}
								size="large"
								treeNodeFilterProp="title"
								showSearch
								onSelect={(v) => onSelectDestinationStation(v)}
								treeData={destinationStations || []}
								allowClear
							/>
						</Form.Item>
					</Col>

					<Col xs={24} md={12} lg={12} xl={12}>
						<Form.Item label="วันออกเดินทาง">
							<DatePicker
								size="large"
								style={{ width: '100%' }}
								value={travelDate ? dayjs(travelDate) : null}
								onChange={handleDateChange}
								format="DD/MM/YYYY"
								disabledDate={disabledDate}
							/>
						</Form.Item>
					</Col>

					<Col xs={24} md={12} lg={12} xl={12}>
						<Form.Item label="ผู้โดยสาร">
							<InputNumber
								size="large"
								min={1}
								max={4}
								value={passengerCount}
								onChange={(value) => onPassengerCountChange(value || 1)}
								style={{ width: '100%' }}
							/>
						</Form.Item>
					</Col>

					<Col span={24}>
						<Form.Item layout="vertical">
							<Button
								size="large"
								variant="solid"
								type="primary"
								style={{ width: '100%' }}
								icon={<SearchOutlined />}
								onClick={onSearch}
								loading={isSearching}
								disabled={!canSearch}
							>
								ค้นหา
							</Button>
						</Form.Item>
					</Col>
				</Row>
			</Form>
		</Card>
	);
};

export default SearchTrip;
