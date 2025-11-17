import { CloseOutlined, ExclamationCircleOutlined, TagOutlined } from '@ant-design/icons';
import { Button, Collapse, Flex, Input, Typography, theme } from 'antd';
import type { CollapseProps } from 'antd';
import React, { useCallback, useMemo, useState } from 'react';

const { Text } = Typography;

interface Props {
	appliedCode?: string;
	discountText: string;
	discountValue: string;
	onClearCode: () => void;
	onApplyCode: (code: string) => Promise<unknown>;
}

const ApplyPromotionForm: React.FC<Props> = ({
	discountText,
	discountValue,
	appliedCode,
	onApplyCode,
	onClearCode,
}) => {
	const { token } = theme.useToken();
	const [activeKeys, setActiveKeys] = useState<string[]>([]);
	const [code, setCode] = useState(appliedCode || '');
	const [loading, setLoading] = useState(false);

	const isCodeValid = useMemo(() => code.trim().length > 0, [code]);

	const handleApplyCode = useCallback(async () => {
		const trimmedCode = code.trim();
		if (!trimmedCode) return;

		try {
			setLoading(true);
			await onApplyCode(trimmedCode);
			setActiveKeys([]);
		} catch (error) {
			console.error('Failed to apply promotion code:', error);
		} finally {
			setLoading(false);
		}
	}, [code, onApplyCode]);

	const handleClearCode = useCallback(() => {
		setCode('');
		onClearCode();
	}, [onClearCode]);

	const handleInputChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
		setCode(e.target.value);
	}, []);

	const handleCollapseChange = useCallback(
		(keys: string | string[]) => {
			if (!appliedCode) {
				const keyArray = Array.isArray(keys) ? keys : [keys];
				setActiveKeys(keyArray);
			}
		},
		[appliedCode],
	);

	const renderPromotionLabel = () => {
		if (!appliedCode) {
			return (
				<div>
					<Text style={{ fontSize: '1em', fontWeight: 500 }}>มีรหัสโปรโมชั่นไหม?</Text>
					<br />
					<Text type="secondary">คลิกเพื่อป้อนรหัสส่วนลดของคุณ</Text>
				</div>
			);
		}

		return (
			<Flex align="center" justify="space-between">
				<div>
					<Text
						style={{
							fontSize: '1em',
							color: token.colorSuccess,
							fontWeight: 500,
						}}
					>
						ใช้รหัสโปรโมชั่นแล้ว: {discountText || appliedCode}
					</Text>
					<br />
					<Text type="secondary">ส่วนลด {discountValue || ''} สำหรับการจองของคุณ</Text>
				</div>
				<Button
					type="text"
					icon={<CloseOutlined />}
					onClick={handleClearCode}
					aria-label="Remove promotion code"
					style={{ color: token.colorError }}
				/>
			</Flex>
		);
	};

	const renderPromotionInput = () => (
		<Flex gap={8}>
			<Input
				placeholder="กรอกโปรโมชั่นโค้ด"
				value={code}
				maxLength={20}
				onChange={handleInputChange}
				onPressEnter={handleApplyCode}
				disabled={loading}
				aria-label="Promotion code input"
				style={{ flex: 1 }}
			/>
			<Button type="primary" disabled={!isCodeValid} loading={loading} onClick={handleApplyCode}>
				ตกลง
			</Button>
		</Flex>
	);

	const collapseItems: CollapseProps['items'] = [
		{
			key: '1',
			label: renderPromotionLabel(),
			children: renderPromotionInput(),
		},
	];

	return (
		<div>
			<Collapse
				activeKey={activeKeys}
				ghost
				style={{ border: 1, borderStyle: 'solid', borderColor: token.colorBorder }}
				onChange={handleCollapseChange}
				expandIcon={() => (
					<TagOutlined
						style={{
							color: appliedCode ? token.colorSuccess : '',
							fontSize: '1.5em',
							paddingTop: 24,
							paddingInline: 8,
						}}
					/>
				)}
				items={collapseItems}
			/>
			<div style={{ marginTop: 16 }}>
				<Text type="secondary" style={{ fontSize: '0.9em' }}>
					<ExclamationCircleOutlined />
					รหัสโปรโมชั่นสามารถใช้ได้ก่อนชำระเงิน และไม่สามารถใช้ร่วมกับข้อเสนออื่น ๆ ได้
				</Text>
			</div>
		</div>
	);
};

export default ApplyPromotionForm;
