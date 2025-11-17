import { Divider, Form, Input, Typography } from 'antd';

import type { PassengerInfo } from '@/types';

const { Title } = Typography;

type Props = {
	passenger: PassengerInfo;
	onChange: (info: PassengerInfo) => void;
};

const PassengerDetailsForm: React.FC<Props> = ({ passenger, onChange }) => {
	// maybe debounce?
	const handleValuesChange = (partial: Partial<PassengerInfo>) => {
		onChange({ ...passenger, ...partial });
	};

	return (
		<Form initialValues={passenger} onValuesChange={handleValuesChange}>
			<Title level={5}>ผู้โดยสารคนที่ {passenger.no}</Title>

			<Form.Item<PassengerInfo> label="ชื่อ" name="name">
				<Input value={passenger.name} />
			</Form.Item>

			<Form.Item<PassengerInfo> label="บัตรประชาชน" name="citizenID">
				<Input value={passenger.citizenID} />
			</Form.Item>

			<Divider />
		</Form>
	);
};

export default PassengerDetailsForm;
