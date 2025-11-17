import { Alert, Button, Divider, Flex, Select, Typography } from 'antd';

import type { PassengerInfo, SeatSlot } from '@/types';

const { Title, Text } = Typography;

type Props = {
	seatSlotById: Map<number, SeatSlot>;
	selectedSeats: number[];
	passengers: PassengerInfo[];
	seatAssignments: Record<number, string>;
	onProcessToPayment: () => void;
	onAssignmentChange: (seatId: number, passengerId: string) => void;
};

const PassengerAssigment: React.FC<Props> = ({
	seatSlotById,
	seatAssignments,
	passengers,
	selectedSeats,
	onProcessToPayment,
	onAssignmentChange,
}) => {
	const passengerOptions = passengers.map((e) => ({
		key: e.id,
		value: e.id,
		label: e.name,
	}));

	const getUnassignedPassengers = () => {
		const assignedPassengerIds = Object.values(seatAssignments);
		return passengers?.filter((p) => !assignedPassengerIds?.includes(p?.id));
	};

	const unassignedPassengers = getUnassignedPassengers();

	if (selectedSeats.length === 0) {
		return (
			<div style={{ textAlign: 'center' }}>
				<Title level={4}> เลือกที่นั่งของคุณ </Title>
				<Text> เลือกที่นั่งที่คุณต้องการจากผังที่นั่งด้านบน </Text>
			</div>
		);
	}

	return (
		<>
			<div>
				<Title level={5} style={{ margin: '0 0 16px 0' }}>
					การเลือกที่นั่งผู้โดยสาร
				</Title>

				{selectedSeats.map((seatId) => {
					const assignedPassengerId = seatAssignments?.[seatId];
					const avaliablePassengers = assignedPassengerId
						? passengerOptions
						: passengerOptions.filter((p) => !Object.values(seatAssignments)?.includes(p.value));

					return (
						<Flex align="center" justify="space-between" style={{ marginBottom: 8 }} key={seatId}>
							<div>ที่นั้ง {seatSlotById.get(seatId)?.name}</div>
							<Select
								style={{ width: 200 }}
								onChange={(value) => onAssignmentChange(seatId, value)}
								value={assignedPassengerId}
								options={avaliablePassengers}
								placeholder="เลือกผู้โดยสาร"
							/>
						</Flex>
					);
				})}
			</div>

			{!!unassignedPassengers.length && (
				<Alert
					style={{ marginTop: 16 }}
					showIcon
					message={`ผู้โดยสาร ${unassignedPassengers?.length} ท่านยังไม่ได้เลือกที่นั้ง`}
					type="warning"
				/>
			)}

			<Divider />

			<Button
				type="primary"
				style={{ width: '100%' }}
				onClick={onProcessToPayment}
				disabled={!!unassignedPassengers.length}
			>
				ดำเนินการชำรระเงิน
			</Button>
		</>
	);
};

export default PassengerAssigment;
