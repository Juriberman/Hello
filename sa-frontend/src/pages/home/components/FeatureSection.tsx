import { DollarOutlined, FormOutlined, ReconciliationOutlined, ShoppingOutlined } from '@ant-design/icons';

import './feature-section.css';

type Feature = { icon: React.ReactNode; title: string; desc: string };
const FEATURES: Feature[] = [
	{
		icon: <ReconciliationOutlined style={{ fontSize: 24 }} />, // อาคาร/การจอง
		title: 'จองตั๋วรถทัวร์ทำอย่างไร?',
		desc: 'จองตั๋วรถทัวร์ออนไลน์ทำได้ง่ายๆเพียงแค่เข้าสู่เว็บไซต์ของเรา เลือกต้นทาง/ปลายทางและวันที่เดินทางที่คุณต้องการ ',
	},
	{
		icon: <ShoppingOutlined style={{ fontSize: 24 }} />, // คืนตั๋ว/เลื่อนตั๋ว
		title: 'ตรวจสอบสัมภาระ?',
		desc: 'สามารถทำได้ง่ายๆ เพียงแค่คลิกที่คำว่า "ตรวจสอบสัมภาระ" ',
	},
	{
		icon: <DollarOutlined style={{ fontSize: 24 }} />, // ช่องทางชำระเงิน
		title: 'ช่องทางชำระเงิน?',
		desc: 'รองรับชำระเงินได้หลายวิธี เช่น QR Code, บัตรเครดิต/เดบิต , เคาน์เตอร์',
	},

	{
		icon: <FormOutlined style={{ fontSize: 24 }} />, // ข้อดีการจองออนไลน์
		title: 'ส่งข้อเสนอแนะ?',
		desc: 'สามารถส่งข้อเสนอแนะให้เราผ่านเว็บไซต์ได้ตลอด 24 ชั่วโมง เพียงแค่คลิกที่คำว่า "ข้อเสนอแนะ" หรือปุ่ม "Report" ',
	},
];

const IconBox: React.FC<{ children: React.ReactNode }> = ({ children }) => (
	<div className="feature-icon" aria-hidden="true">
		{children}
	</div>
);

export const FeatureSection = () => (
	<section
		className="features"
		aria-label="ข้อมูลการใช้งาน"
		style={{ maxWidth: '960px', marginInline: 'auto', padding: 16 }}
	>
		<div className="features-grid">
			{FEATURES.map((f) => (
				<article className="feature-card" key={f.title}>
					<IconBox>{f.icon}</IconBox>
					<div className="feature-body">
						<h3>{f.title}</h3>
						<p>{f.desc}</p>
					</div>
				</article>
			))}
		</div>
	</section>
);
