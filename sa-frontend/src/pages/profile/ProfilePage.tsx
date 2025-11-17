import { MailOutlined, PhoneOutlined, UserOutlined } from '@ant-design/icons';
import { Avatar, Button, Card, Skeleton, Tabs, type TabsProps, Typography } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useState } from 'react';

import { type FetchFunction, useGenericData } from '@/hooks/useGenericData';
import { userService } from '@/services/userService';
import type { UserProfile } from '@/types';

import BookingTab from './components/BookingTab';
import EditProfileTab, { type UpdateProfileField } from './components/EditProfileTab';

const { Title, Text } = Typography;

const SettingsTab = () => {
	return (
		<Button type="primary" danger>
			ลบบัญชี
		</Button>
	);
};

const profileFetcher: FetchFunction<UserProfile> = async (_, signal) => {
	const result = await userService.getProfile(signal);
	if (!result.success) {
		throw new Error(result.message);
	}
	return { data: result.data, total: 1 };
};

const ProfilePage = () => {
	const [activeTabKey, setActiveTabKey] = useState('1');
	const [messageApi, messageContext] = useMessage();
	const { data: profile, loading, refetch } = useGenericData(profileFetcher);

	if (loading && !profile) {
		return <Skeleton />;
	}

	const handleUpdateProfile = async (values: UpdateProfileField) => {
		// todo re-fresh login user
		const result = await userService.updateProfile({
			name: values.name,
			citizen_id: values.citizen_id,
			phone: values.phone,
			email: values.email,
		});

		if (!result.success) {
			messageApi?.open({ type: 'error', content: result.message });
			return;
		}

		messageApi?.open({ type: 'success', content: result.message });
		refetch();
	};

	const tabs: TabsProps['items'] = [
		{
			key: '1',
			label: 'การจองขอฉัน',
			children: <BookingTab />,
		},
		{
			key: '2',
			label: 'แก้ไขโปรไฟล์',
			children: <EditProfileTab onUpdateProfile={handleUpdateProfile} initials={{ ...profile }} />,
		},
		{
			key: '3',
			label: 'ตั้งค่า',

			children: <SettingsTab />,
		},
	];

	const handleTabChange = (key: string) => setActiveTabKey(key);

	return (
		<div style={{ maxWidth: 960, margin: '0 auto', padding: 24 }}>
			{messageContext}
			<Card style={{ marginBottom: 24 }}>
				<div style={{ display: 'flex', alignItems: 'center' }}>
					<Avatar size={100} icon={<UserOutlined />} />
					<div style={{ marginLeft: 24 }}>
						<Title level={4}>{profile?.name}</Title>
						<Text>
							<PhoneOutlined /> {profile?.phone}
						</Text>
						<br />
						<Text>
							<MailOutlined /> {profile?.email}
						</Text>
					</div>
				</div>
			</Card>

			<Card>
				<Tabs activeKey={activeTabKey} onChange={handleTabChange} items={tabs}></Tabs>
			</Card>
		</div>
	);
};

export default ProfilePage;
