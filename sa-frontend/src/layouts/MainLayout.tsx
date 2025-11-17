import { Layout } from 'antd';
import React from 'react';
import { Outlet } from 'react-router';

import AppHeader from '@/components/AppHeader';

const { Content } = Layout;

const MAX_WIDTH = 960;

const MainLayout: React.FC = () => {
	return (
		<Layout style={{ minHeight: '100vh' }}>
			<AppHeader />
			<Content style={{ width: '100%', maxWidth: MAX_WIDTH, marginInline: 'auto', padding: 16 }}>
				<Outlet />
			</Content>
		</Layout>
	);
};

export default MainLayout;
