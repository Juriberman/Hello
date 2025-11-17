import { Button, Drawer, Space } from 'antd';

type Props = {
	title?: React.ReactNode;
	open?: boolean;
	onClose?: () => void;
	onSubmit?: () => void;
	children?: React.ReactNode;
};

const Panel: React.FC<Props> = ({ title, open, onClose, onSubmit, children }) => {
	return (
		<Drawer
			title={title}
			width={580}
			onClose={onClose}
			open={open}
			extra={
				<Space>
					<Button onClick={onClose}>Cancel</Button>
					<Button onClick={onSubmit} type="primary">
						Submit
					</Button>
				</Space>
			}
		>
			{children}
		</Drawer>
	);
};

export default Panel;
