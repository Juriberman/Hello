import { LogoutOutlined, UserOutlined } from '@ant-design/icons';
import { Avatar, Button, Dropdown, Layout, type MenuProps, Space } from 'antd';
import { NavLink } from 'react-router';

import busLogo from '@/assets/bus-logo.png';
import { useAuth } from '@/hooks/useAuth';

const { Header } = Layout;

const haaderStyle: React.CSSProperties = {
	display: 'flex',
	alignItems: 'center',
	backgroundColor: '#fff',
	boxShadow:
		'rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0) 0px 0px 0px 0px, rgba(0, 0, 0, 0.05) 0px 1px 2px 0px',
	padding: 16,
};

const MAX_WIDTH = 960;

const AuthUser = () => {
	const { user, isAuthenticated, logout } = useAuth();

	const handleLogout = () => {
		logout();
		// force hard refresh
		window.location.href = '/';
	};

	if (!isAuthenticated || !user) {
		return (
			<NavLink to="/login">
				<Button type="primary">สมัครสมาชิก / เข้าสู่ระบบ</Button>
			</NavLink>
		);
	}

	const items: MenuProps['items'] = [
		{
			key: 'email',
			label: <>{user.email}</>,
			disabled: true,
		},
		{
			key: 'profile',
			label: <NavLink to="/profile">โปรไฟล์</NavLink>,
			icon: <UserOutlined />,
		},
		{
			type: 'divider',
		},
		{
			key: 'logout',
			label: <span onClick={handleLogout}>ล็อกเอ้าท์</span>,
			icon: <LogoutOutlined />,
		},
	];

	return (
		<Dropdown menu={{ items }} placement="bottomRight" arrow>
			<div style={{ display: 'flex', alignItems: 'center', cursor: 'pointer' }}>
				<Avatar style={{ backgroundColor: '#1677ff' }} icon={<UserOutlined />} />
			</div>
		</Dropdown>
	);
};

const AppHeader = () => (
	<Header style={haaderStyle}>
		<div style={{ maxWidth: MAX_WIDTH, display: 'flex', flex: '1 1 auto', marginInline: 'auto' }}>
			<img src={busLogo} alt="bus logo" style={{ width: 64, height: 64, marginRight: 5, marginLeft: 0 }} />
			<h3 style={{ margin: 0, marginRight: 'auto' }}>BusBooking</h3>
			<Space size="large">
				<NavLink to="/">หน้าหลัก</NavLink>
				<NavLink to="/feedback" style={{ color: '#000' }}>
					ข้อเสนอแนะ
				</NavLink>
				<NavLink to="/baggage-lookup" style={{ color: '#000' }}>
					ตรวจสอบสัมภาระ
				</NavLink>
				<AuthUser />
			</Space>
		</div>
	</Header>
);

export default AppHeader;
