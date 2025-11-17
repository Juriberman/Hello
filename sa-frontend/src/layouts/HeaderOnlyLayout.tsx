import { Layout } from 'antd';
import React from 'react';
import { Outlet } from 'react-router';

import AppHeader from '@/components/AppHeader';

const { Content } = Layout;

const HeaderOnlyLayout: React.FC = () => {
	return (
		<Layout style={{ minHeight: '100vh' }}>
			<AppHeader />
			<Content>
				<Outlet />
			</Content>
		</Layout>
	);
};

export default HeaderOnlyLayout;
