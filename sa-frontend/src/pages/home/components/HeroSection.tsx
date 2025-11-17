import './hero-section.css';

type Props = {
	children?: React.ReactNode;
};

const HeroSection: React.FC<Props> = ({ children }) => {
	return (
		<section className="hero">
			{/* Background Pattern */}
			<div className="hero-pattern">
				<div className="circle circle-top"></div>
				<div className="circle circle-bottom"></div>
			</div>

			<div className="words">
				<h1> การเดินทางของคุณเริ่มต้นที่นี่ </h1>
				<p>
					{' '}
					จองตั๋วรถบัสที่สะดวกสบายและเชื่อถือได้ทั่วประเทศอย่างง่ายดาย เปรียบเทียบราคา เลือกที่นั่ง
					และเดินทางอย่างมั่นใจ{' '}
				</p>
			</div>

			{children}

			<div className="claims">
				<h2> บริการจองตั๋วรถทัวร์ ผ่านระบบจองตั๋วออนไลน์ </h2>
				<p>
					เราคือเว็บไซต์ที่ให้บริการจองตั๋วรถทัวร์ออนไลน์ที่มีความปลอดภัยที่สุดไม่ว่าจะเป็นข้อมูลส่วนตัว
					ข้อมูลการชำระเงิน และยังสามารถทำการจองตั๋วได้ตลอด 24 ชั่วโมง
				</p>
				<p>บริการของเราได้รับความไว้วางใจจากนักเดินทางมากกว่า 0 คน</p>
			</div>
		</section>
	);
};

export default HeroSection;
