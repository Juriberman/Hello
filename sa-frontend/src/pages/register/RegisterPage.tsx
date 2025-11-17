import { Button, Divider, Flex, Form, Input } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { Link, useNavigate } from 'react-router';

import { useAuth } from '@/hooks/useAuth';
import { wait } from '@/utils/wait';

type FieldType = {
	email: string;
	confirm: string;
	password: string;
};

const ErrorMessage: React.FC<{ error: Error }> = ({ error }) => {
	return (
		<div>
			<div>{error.message}</div>
			<div>{typeof error.cause === 'string' ? error.cause : ''}</div>
		</div>
	);
};

const RegisterPage: React.FC = () => {
	const navigate = useNavigate();
	const { register, isLoading } = useAuth();
	const [messageApi, messageCtx] = useMessage();

	const onFinish = async (values: FieldType) => {
		try {
			await register({ email: values.email, password: values.password });
			messageApi.open({ type: 'success', content: 'regsiter successfully' });
			await wait(2000);
			navigate('/login');
		} catch (err) {
			if (err instanceof Error) {
				messageApi.open({ type: 'error', content: <ErrorMessage error={err} /> });
			}
			console.error(err);
		}
	};

	return (
		<Flex vertical={true} justify="center" align="center" style={{ height: '100vh' }}>
			{messageCtx}
			<div
				style={{
					width: 320,
					padding: 20,
					borderRadius: 8,
					boxShadow: 'rgba(149, 157, 165, 0.2) 0px 8px 24px',
				}}
			>
				<h2 style={{ textAlign: 'center' }}>Register</h2>
				<Form
					name="basic"
					layout="vertical"
					initialValues={{ remember: true }}
					onFinish={onFinish}
					autoComplete="off"
				>
					<Form.Item<FieldType>
						label="Email"
						name="email"
						rules={[{ required: true, message: 'please input your email!' }]}
					>
						<Input variant="filled" />
					</Form.Item>

					<Form.Item<FieldType>
						label="Password"
						name="password"
						rules={[{ required: true, message: 'please input your password!' }]}
					>
						<Input.Password variant="filled" autoComplete="new-password" />
					</Form.Item>

					<Form.Item<FieldType>
						label="Confirm Password"
						name="confirm"
						rules={[
							{ required: true, message: 'please input your password!' },
							({ getFieldValue }) => ({
								validator(_, value) {
									if (!value || getFieldValue('password') === value) {
										return Promise.resolve();
									}
									return Promise.reject(new Error('password that you entered do not match!'));
								},
							}),
						]}
					>
						<Input.Password variant="filled" autoComplete="new-password" />
					</Form.Item>

					<Divider />

					<Form.Item label={null}>
						<Button
							type="primary"
							htmlType="submit"
							style={{ width: '100%' }}
							size="large"
							loading={isLoading}
						>
							Register
						</Button>
					</Form.Item>
				</Form>
				<span style={{ fontSize: '.85em', textAlign: 'center' }}>
					Already have an account? <Link to="/login">login</Link>
				</span>
			</div>
		</Flex>
	);
};

export default RegisterPage;
