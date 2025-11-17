import { UserOutlined } from '@ant-design/icons';
import { Avatar, Divider, Flex, Input, Layout, Menu, type MenuProps, Popover } from 'antd';
import { useState } from 'react';
import { Outlet } from 'react-router';

import { useAuth } from '@/hooks/useAuth';

const siderStyle: React.CSSProperties = {
	overflow: 'auto',
	height: '100vh',
	position: 'sticky',
	insetInlineStart: 0,
	top: 0,
	bottom: 0,
	scrollbarWidth: 'thin',
	scrollbarGutter: 'stable',
};

type Props = {
	menuItems: MenuProps['items'];
	selectedMenus: string[];
};

const LogedInUser = () => {
	const { user, logout } = useAuth();
	const [open, setOpen] = useState(false);

	const handleOpenChange = (newOpen: boolean) => {
		setOpen(newOpen);
	};

	// Todo:
	const handleClick = () => {
		logout();
		// full refresh
		window.location.href = '/login';
	};

	const content = (
		<div>
			<button onClick={handleClick}>Logout</button>
		</div>
	);

	return (
		<Popover content={content} trigger="click" open={open} onOpenChange={handleOpenChange}>
			<Flex gap={16} style={{ padding: 16, cursor: 'pointer' }} align="center">
				<Avatar icon={<UserOutlined />} style={{ flex: '0 0 auto' }} />
				<span style={{ whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
					{user?.email}
				</span>
			</Flex>
		</Popover>
	);
};

const Dashboard: React.FC<Props> = ({ menuItems, selectedMenus: selectedKeys }) => {
	return (
		<Layout hasSider>
			<Layout.Sider theme="light" style={siderStyle} width={240} collapsible>
				<Flex vertical={true} style={{ height: '100%' }}>
					<div style={{ padding: '16px' }}>
						<Input variant="filled" placeholder="filter model" />
					</div>
					<Divider style={{ margin: 0 }} />
					<Menu mode="inline" selectedKeys={selectedKeys} items={menuItems} style={{ border: 'none' }} />
					<Divider style={{ margin: 'auto 0 0 0' }} />
					<LogedInUser />
				</Flex>
			</Layout.Sider>
			<Layout style={{ height: '100vh', overflow: 'auto' }}>
				<Layout.Content style={{ padding: '24px 16px 0' }}>
					<Outlet />
				</Layout.Content>
			</Layout>
		</Layout>
	);
};

export default Dashboard;
