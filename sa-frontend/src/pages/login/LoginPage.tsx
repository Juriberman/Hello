import { Button, Divider, Flex, Form, Input } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router';

import { useAuth } from '@/hooks/useAuth';
import { wait } from '@/utils/wait';

type FieldType = {
	email: string;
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

const LoginPage: React.FC = () => {
	const navigate = useNavigate();
	const { login, isLoading } = useAuth();
	const [messageApi, messageCtx] = useMessage();
	const [shouldRedirect, setShouldRediret] = useState(false);

	const onFinish = async (values: FieldType) => {
		try {
			await login({ email: values.email, password: values.password });
			messageApi.open({ type: 'success', content: 'login successfully' });
			await wait(2000);
			setShouldRediret(true);
		} catch (err) {
			if (err instanceof Error) {
				messageApi.open({ type: 'error', content: <ErrorMessage error={err} /> });
			}
			console.error(err);
		}
	};

	// workaround when router's route is changed
	useEffect(() => {
		if (shouldRedirect) {
			navigate('/', { replace: true });
		}
	}, [shouldRedirect, navigate]);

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
				<h2 style={{ textAlign: 'center' }}>Login</h2>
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
						rules={[{ required: true, message: 'Please input your email!' }]}
					>
						<Input variant="filled" />
					</Form.Item>

					<Form.Item<FieldType>
						label="Password"
						name="password"
						rules={[{ required: true, message: 'Please input your password!' }]}
					>
						<Input.Password variant="filled" />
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
							Login
						</Button>
					</Form.Item>
				</Form>
				<span style={{ fontSize: '.85em', textAlign: 'center' }}>
					Don't have an account? <Link to="/register">register</Link>
				</span>
			</div>
		</Flex>
	);
};

export default LoginPage;
