import { Button, Form, Input } from 'antd';

export type UpdateProfileField = {
	name: string;
	email: string;
	phone: string;
	citizen_id: string;
};

type Props = {
	initials?: Partial<UpdateProfileField>;
	onUpdateProfile: (values: UpdateProfileField) => void;
};

const EditProfileTab: React.FC<Props> = ({ initials, onUpdateProfile }) => {
	const onFinish = async (values: UpdateProfileField) => {
		onUpdateProfile(values);
	};

	return (
		<Form layout="vertical" onFinish={onFinish} initialValues={initials}>
			<Form.Item label="ชื่อ นามสกุล" name="name" rules={[{ required: true }]}>
				<Input />
			</Form.Item>
			<Form.Item label="อีเมล" name="email" rules={[{ required: true, type: 'email' }]}>
				<Input />
			</Form.Item>
			<Form.Item label="เบอร์โทร" name="phone" rules={[{ required: true }]}>
				<Input />
			</Form.Item>
			<Form.Item label="เลขบัตรประชาชน" name="citizen_id" rules={[{ required: true }]}>
				<Input />
			</Form.Item>
			<Form.Item>
				<Button type="primary" htmlType="submit">
					บันทึก
				</Button>
			</Form.Item>
		</Form>
	);
};

export default EditProfileTab;
