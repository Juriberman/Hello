import { Button } from 'antd';

import type { SeatLayout } from '@/types';

import './bus-layout-visualization.css';

type Props = {
	seatLayout: SeatLayout;
	selectedSeats: number[];
	onToggleSeat: (seatId: number) => void;
};

const BusLayoutVisualization: React.FC<Props> = ({ seatLayout, selectedSeats, onToggleSeat }) => {
	return (
		<div className="bus">
			<h3 style={{ textAlign: 'center' }}>หน้ารถ</h3>
			<div className="seat-layout">
				{seatLayout.layout.map((row, i) =>
					row.slots.map((seat, j) =>
						seat.type === 'space' ? (
							<span key={seatLayout.layout.length * i + j}></span>
						) : (
							<Button
								key={seatLayout.layout.length * i + j}
								onClick={() => onToggleSeat(seat.id)}
								disabled={seat.status !== 'available'}
								style={{ width: 48, height: 48 }}
								color={
									seat.status === 'available' ? (selectedSeats.includes(seat.id) ? 'green' : 'blue') : 'red'
								}
								variant={selectedSeats.includes(seat.id) ? 'solid' : 'filled'}
							>
								{seat.name}
							</Button>
						),
					),
				)}
			</div>
		</div>
	);
};

export default BusLayoutVisualization;
