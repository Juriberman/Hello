import { Button, Card, Col, Descriptions, Empty, Form, Input, Row, Tag, Typography } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useState } from 'react';

import { baggageService } from '@/services/baggageService';
import { passengerService } from '@/services/passengerService';
import { tripService } from '@/services/tripService';
import type { Baggage, BaggageStatus, BaggageType, Passenger, QueryOption, Trip } from '@/types';

const { Title, Text } = Typography;

/* ---------------- helpers (type-safe, no any) ---------------- */

function normalizePhone(raw: string): string {
	return raw.replace(/\D/g, '');
}

function pickStr(obj: unknown, key: string): string | undefined {
	if (obj && typeof obj === 'object') {
		const v = (obj as Record<string, unknown>)[key];
		return typeof v === 'string' ? v : undefined;
	}
	return undefined;
}

function statusColor(label?: unknown): string {
	const s = typeof label === 'string' ? label.toLowerCase() : '';
	if (s.includes('ready')) return 'blue';
	if (s.includes('check')) return 'orange';
	if (s.includes('load')) return 'green';
	if (s.includes('delay')) return 'gold';
	if (s.includes('lost')) return 'red';
	return 'default';
}

function pickVehiclePlate(vehicle: unknown): string | undefined {
	// รองรับหลายชื่อฟิลด์ที่พบได้บ่อย
	const candidates = ['license_plate', 'plate', 'registration', 'reg', 'code', 'no'];
	for (const k of candidates) {
		const v = pickStr(vehicle, k);
		if (v) return v;
	}
	return undefined;
}

function formatTrip(t: Trip): { route: string; date: string; time: string; plate: string } {
	const origin = t.route?.origin?.name ?? '';
	const dest = t.route?.destination?.name ?? '';
	const route = origin && dest ? `${origin} → ${dest}` : origin || dest || '—';

	// บาง backend เก็บเวลาเป็น string แยกต่างหาก
	const explicitTime =
		pickStr(t, 'departure_time') ?? pickStr(t, 'depart_time') ?? pickStr(t, 'time') ?? '';

	const tsLike =
		(t as unknown as { departure_timestamp?: number | string }).departure_timestamp ??
		(t as unknown as { departure_at?: number | string }).departure_at ??
		(t as unknown as { date?: number | string }).date ??
		null;

	let date = '—';
	let time = explicitTime;

	if (tsLike) {
		const d = new Date(tsLike);
		if (!Number.isNaN(d.getTime())) {
			date = d.toLocaleDateString('en-GB'); // dd/MM/yyyy (ค.ศ.)
			if (!time) {
				time = d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }); // 24-ชม.
			}
		}
	}

	const plate = pickVehiclePlate((t as unknown as { vehicle?: unknown }).vehicle) ?? '—';

	return { route, date, time: time || '—', plate };
}

/* ---------------- view model ---------------- */

type Detail = {
	baggage_id: string;
	passenger: string;
	phone: string;
	tripRoute: string;
	tripDate: string;
	tripTime: string;
	tripPlate: string; // ทะเบียนรถ
	typeLabel: string;
	statusLabel: string;
};

/* ---------------- page ---------------- */

export default function BaggageLookupPage() {
	const [form] = Form.useForm<{ phone: string }>();
	const [messageApi, ctx] = useMessage();

	const [items, setItems] = useState<Detail[]>([]);
	const [loading, setLoading] = useState(false);

	const onFinish = async (values: { phone?: string }) => {
		try {
			setLoading(true);
			const phoneInput = normalizePhone(values.phone ?? '');
			if (!phoneInput) {
				setItems([]);
				messageApi.warning('กรุณากรอกเบอร์โทรศัพท์');
				return;
			}

			const q: QueryOption = { pagination: { page: 1, page_size: 100 }, filter: '', orders: [] };

			const [paxRes, bagRes, typeRes, statRes, tripRes] = await Promise.all([
				passengerService.getPassengers(q),
				baggageService.getBaggages(q),
				baggageService.getBaggageTypes(q),
				baggageService.getBaggageStatuses(q),
				tripService.getTrips(q),
			]);

			if (!paxRes.success) throw new Error(paxRes.message);
			if (!bagRes.success) throw new Error(bagRes.message);

			const matched: Passenger[] = paxRes.data.records.filter(
				(p: Passenger) => normalizePhone(p.phone) === phoneInput,
			);
			if (matched.length === 0) {
				setItems([]);
				messageApi.info('ไม่พบผู้โดยสารที่ใช้เบอร์นี้');
				return;
			}

			// maps
			const paxInfo = new Map<number, { name: string; phone: string }>();
			for (const p of matched) paxInfo.set(p.id, { name: p.name, phone: p.phone });

			const typeMap = new Map<number, string>();
			if (typeRes.success) {
				for (const t of typeRes.data.records as BaggageType[]) {
					typeMap.set(t.id, t.name ?? pickStr(t, 'type') ?? pickStr(t, 'Type') ?? `Type #${t.id}`);
				}
			}

			const statusMap = new Map<number, string>();
			if (statRes.success) {
				for (const s of statRes.data.records as BaggageStatus[]) {
					statusMap.set(s.id, s.name ?? pickStr(s, 'status') ?? pickStr(s, 'Status') ?? `Status #${s.id}`);
				}
			}

			const tripMap = new Map<number, Trip>();
			if (tripRes.success) {
				for (const t of tripRes.data.records as Trip[]) tripMap.set(t.id, t);
			}

			// กรองเฉพาะสัมภาระของผู้โดยสารที่พบ
			const passengerIds = new Set<number>(matched.map((p) => p.id));
			const filtered = bagRes.data.records.filter((b: Baggage) => passengerIds.has(b.passenger_id));

			const mapped: Detail[] = filtered.map((e: Baggage) => {
				const p = paxInfo.get(e.passenger_id);
				const t: Trip | undefined = e.trip ?? (e.trip_id ? tripMap.get(e.trip_id) : undefined);
				const trip = t ? formatTrip(t) : { route: '—', date: '—', time: '—', plate: '—' };

				const typeLabel =
					e.baggage_type?.name ??
					pickStr(e.baggage_type, 'type') ??
					pickStr(e.baggage_type, 'Type') ??
					typeMap.get(e.baggage_type_id) ??
					'—';

				const statusLabel =
					e.baggage_status?.name ??
					pickStr(e.baggage_status, 'status') ??
					pickStr(e.baggage_status, 'Status') ??
					statusMap.get(e.baggage_status_id) ??
					'—';

				return {
					baggage_id: e.baggage_id,
					passenger: e.passenger?.name ?? p?.name ?? '',
					phone: p?.phone ?? '',
					tripRoute: trip.route,
					tripDate: trip.date,
					tripTime: trip.time,
					tripPlate: trip.plate, // set ทะเบียนรถ
					typeLabel,
					statusLabel,
				};
			});

			setItems(mapped);
		} catch (err) {
			messageApi.error(err instanceof Error ? err.message : 'ค้นหาล้มเหลว');
		} finally {
			setLoading(false);
		}
	};

	return (
		<>
			{ctx}
			<Card style={{ margin: 16 }}>
				<Title level={4} style={{ marginBottom: 16 }}>
					ตรวจสอบสัมภาระด้วยเบอร์โทรศัพท์
				</Title>

				<Form form={form} layout="vertical" onFinish={onFinish}>
					<Row gutter={12}>
						<Col xs={24} md={10}>
							<Form.Item
								name="phone"
								label="เบอร์โทรศัพท์"
								rules={[{ required: true, message: 'กรุณากรอกเบอร์โทรศัพท์' }]}
							>
								<Input
									inputMode="tel"
									placeholder="เช่น 081xxxxxxx"
									maxLength={20}
									onPressEnter={() => form.submit()}
									allowClear
								/>
							</Form.Item>
						</Col>
						<Col xs={24} md="auto">
							<Form.Item label=" " colon={false}>
								<Button type="primary" htmlType="submit" loading={loading}>
									แสดงข้อมูล
								</Button>
							</Form.Item>
						</Col>
					</Row>
				</Form>
			</Card>

			<div style={{ margin: 16 }}>
				{items.length === 0 && !loading ? (
					<Empty description="กรุณากรอกเบอร์โทรศัพท์" />
				) : (
					items.map((d) => (
						<Card key={`${d.baggage_id}-${d.tripRoute}-${d.phone}`} style={{ marginBottom: 16 }}>
							<Title level={5} style={{ marginTop: 0, marginBottom: 12 }}>
								รายละเอียดกระเป๋า
							</Title>
							<Descriptions
								column={1}
								colon={false}
								styles={{
									label: { width: 220, fontWeight: 600 },
									content: { whiteSpace: 'pre-wrap' },
								}}
								size="middle"
							>
								<Descriptions.Item label="หมายเลขกระเป๋า">
									<Text strong>{d.baggage_id}</Text>
								</Descriptions.Item>
								<Descriptions.Item label="ชื่อผู้โดยสาร">{d.passenger || '—'}</Descriptions.Item>
								<Descriptions.Item label="เบอร์โทรศัพท์">{d.phone || '—'}</Descriptions.Item>
								<Descriptions.Item label="เที่ยวรถ">{d.tripRoute || '—'}</Descriptions.Item>
								<Descriptions.Item label="วันที่เดินทาง">{d.tripDate || '—'}</Descriptions.Item>
								<Descriptions.Item label="เวลาเดินทาง">{d.tripTime || '—'}</Descriptions.Item>
								<Descriptions.Item label="ทะเบียนรถ">{d.tripPlate || '—'}</Descriptions.Item>
								<Descriptions.Item label="ประเภทกระเป๋า">{d.typeLabel || '—'}</Descriptions.Item>
								<Descriptions.Item label="สถานะกระเป๋า">
									<Tag color={statusColor(d.statusLabel)} style={{ fontWeight: 600 }}>
										{d.statusLabel || '—'}
									</Tag>
								</Descriptions.Item>
							</Descriptions>
						</Card>
					))
				)}
			</div>
		</>
	);
}
