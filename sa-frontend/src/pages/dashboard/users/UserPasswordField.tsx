import { Col, Form, Input, Row, Space, Switch } from 'antd';
import { useState } from 'react';

import { type FormMode } from '@/components/GenericDataTable';

export const UserPasswordFiled: React.FC<{ mode: FormMode }> = ({ mode }) => {
	const [show, setShow] = useState(false);

	return (
		<>
			{mode === 'edit' && (
				<Space style={{ marginBottom: 16 }}>
					<Switch checked={show} onChange={() => setShow(!show)} />
					<span>change password</span>
				</Space>
			)}
			{(show || mode !== 'edit') && (
				<Row gutter={16}>
					<Col span={12}>
						<Form.Item
							name="password"
							label="password"
							rules={[{ required: true, message: 'please enter password' }]}
						>
							<Input.Password autoComplete="new-password" />
						</Form.Item>
					</Col>
					<Col span={12}>
						<Form.Item
							name="confirm"
							label="confirm password"
							dependencies={['password']}
							hasFeedback
							rules={[
								{
									required: true,
									message: 'please confirm your password!',
								},
								({ getFieldValue }) => ({
									validator(_, value) {
										if (!value || getFieldValue('password') === value) {
											return Promise.resolve();
										}
										return Promise.reject(new Error('the new password that you entered do not match!'));
									},
								}),
							]}
						>
							<Input.Password autoComplete="new-password" />
						</Form.Item>
					</Col>
				</Row>
			)}
		</>
	);
};
