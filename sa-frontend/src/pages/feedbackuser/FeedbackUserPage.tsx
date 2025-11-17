import { Button, Card, Col, Form, Input, Row, Select, message } from 'antd';
import React, { useState } from 'react';

import { feedbackService } from '@/services/feedbackService';

import { useFeedbackTypes } from '../home/hooks/useFeedbackTypes';

const { TextArea } = Input;

const FeedbackUserPage: React.FC = () => {
	const { options: typeOptions, loading: loadingTypes } = useFeedbackTypes();
	const [form] = Form.useForm();
	const [submitting, setSubmitting] = useState(false);

	const onFinish = async (values: Record<string, unknown>) => {
		const typeName = (values.feedbackTypeId as { label: string }).label;
		const payload = {
			name: values.name,
			email: values.email,
			phonenumber: values.phone, // required
			feedback_details: values.detail, // required
			feedback_type_name: typeName, // required (เป็น "ชื่อ", ไม่ใช่ id)
			...(values.bookingNo ? { booking_id: Number(values.bookingNo) || undefined } : {}),
			...(values.plateNo ? { license_plate: values.plateNo } : {}),
		};

		try {
			setSubmitting(true);
			const res = await feedbackService.sendFeedback(payload);

			if (!res.success) {
				throw new Error(res.message);
			}

			message.success('ส่งรายงานเรียบร้อย ขอบคุณสำหรับคำติชม');
			form.resetFields();
		} catch (e) {
			message.error(`ส่งไม่สำเร็จ: ${(e as { message?: string })?.message || 'เกิดข้อผิดพลาด'}`);
		} finally {
			setSubmitting(false);
		}
	};

	return (
		<Card title="Report & Feedback">
			{/* ต้องใส่ onFinish ด้วย */}
			<Form form={form} layout="vertical" onFinish={onFinish}>
				<Row gutter={[24, 0]}>
					<Col xs={24} md={12}>
						<Form.Item label="ชื่อ" name="name" rules={[{ required: true, message: 'กรุณากรอกชื่อ' }]}>
							<Input placeholder="กรุณากรอกชื่อ" />
						</Form.Item>
					</Col>

					<Col xs={24} md={12}>
						<Form.Item
							label="Email"
							name="email"
							rules={[{ required: true, type: 'email', message: 'รูปแบบอีเมลไม่ถูกต้อง' }]}
						>
							<Input placeholder="กรุณากรอกอีเมล" />
						</Form.Item>
					</Col>

					<Col xs={24} md={12}>
						<Form.Item
							label="เบอร์โทรศัพท์"
							name="phone"
							rules={[{ required: true, message: 'กรุณากรอกเบอร์โทรศัพท์' }]}
						>
							<Input placeholder="กรุณากรอกเบอร์โทรศัพท์" />
						</Form.Item>
					</Col>

					<Col xs={24} md={12}>
						<Form.Item
							label="ประเภทข้อเสนอแนะ"
							name="feedbackTypeId"
							rules={[{ required: true, message: 'กรุณาเลือกประเภทข้อเสนอแนะ' }]}
						>
							<Select
								labelInValue
								placeholder="-- กรุณาเลือกประเภท --"
								options={typeOptions}
								loading={loadingTypes}
								showSearch
								filterOption={(input, option) =>
									(option?.label as string)?.toLowerCase().includes(input.toLowerCase())
								}
								allowClear
							/>
						</Form.Item>
					</Col>

					<Col xs={24} md={12}>
						<Form.Item label="หมายเลขการจอง" name="bookingNo">
							<Input placeholder="กรุณากรอกหมายเลขการจอง" />
						</Form.Item>
					</Col>

					<Col xs={24} md={12}>
						<Form.Item label="ป้ายทะเบียนรถ" name="plateNo">
							<Input placeholder="กรุณากรอกป้ายทะเบียนรถ" />
						</Form.Item>
					</Col>

					<Col span={24}>
						<Form.Item
							label="รายละเอียด"
							name="detail"
							rules={[{ required: true, message: 'กรุณากรอกรายละเอียด' }]}
						>
							<TextArea placeholder="กรุณากรอกรายละเอียด" autoSize={{ minRows: 5, maxRows: 10 }} />
						</Form.Item>
					</Col>

					<Col span={24}>
						<Form.Item>
							<Button
								size="large"
								type="primary"
								htmlType="submit"
								style={{ width: '100%' }}
								loading={submitting}
								disabled={loadingTypes}
							>
								ส่ง
							</Button>
						</Form.Item>
					</Col>
				</Row>
			</Form>
		</Card>
	);
};

export default FeedbackUserPage;
