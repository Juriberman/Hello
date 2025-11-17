import { Button, DatePicker, Form, Input, Select, Space } from 'antd';
import dayjs, { type Dayjs } from 'dayjs';

const { RangePicker } = DatePicker;

type PromotionFilterProps = {
	onFilter: (filter: string) => void;
};

type PromotionSearchParams = {
	search?: string;
	discount_type?: 'fixed' | 'percent';
	status?: 'active' | 'inactive';
	valid_range?: [Dayjs, Dayjs];
	created_at?: [Dayjs, Dayjs];
	updated_at?: [Dayjs, Dayjs];
};

function andOrChain(clauses: string[], base?: string): string {
	if (!clauses.length) return base ?? '';
	if (!base) return clauses.join(' OR ');
	return clauses.map((c) => `${c} AND ${base}`).join(' OR ');
}

function buildPromotionSearchFilter(params: PromotionSearchParams): string {
	const { search, discount_type, status, valid_range, created_at, updated_at } = params;

	const base: string[] = [];
	if (discount_type) base.push(`discount_type = '${discount_type}'`);

	if (valid_range) {
		const [begins, ends] = valid_range;
		base.push(`starts_at <= '${ends.format('YYYY-MM-DD HH:mm:ss')}'`);
		base.push(`ends_at >= '${begins.format('YYYY-MM-DD HH:mm:ss')}'`);
	}
	if (created_at) {
		const [b, e] = created_at;
		base.push(`created_at > '${b.format('YYYY-MM-DD HH:mm:ss')}'`);
		base.push(`created_at < '${e.format('YYYY-MM-DD HH:mm:ss')}'`);
	}
	if (updated_at) {
		const [b, e] = updated_at;
		base.push(`updated_at > '${b.format('YYYY-MM-DD HH:mm:ss')}'`);
		base.push(`updated_at < '${e.format('YYYY-MM-DD HH:mm:ss')}'`);
	}
	let withBase = base.join(' AND ');

	const now = dayjs().format('YYYY-MM-DD HH:mm:ss');
	if (status === 'active') {
		const activeClause = `starts_at <= '${now}' AND ends_at >= '${now}'`;
		withBase = andOrChain([activeClause], withBase);
	} else if (status === 'inactive') {
		const inactiveClauses = [`ends_at < '${now}'`, `starts_at > '${now}'`];
		withBase = andOrChain(inactiveClauses, withBase);
	}

	if (search && search.trim()) {
		const s = search.trim();
		if (withBase) {
			return (
				`name ~ '${s}' AND ${withBase} ` +
				`OR promotion_code ~ '${s}' AND ${withBase} ` +
				`OR description ~ '${s}' AND ${withBase}`
			);
		}
		return `name ~ '${s}' OR promotion_code ~ '${s}' OR description ~ '${s}'`;
	}

	return withBase;
}

export default function PromotionFilter({ onFilter }: PromotionFilterProps) {
	const [form] = Form.useForm();

	const handleFinish = (values: PromotionSearchParams) => {
		onFilter(buildPromotionSearchFilter(values));
	};

	const handleReset = () => {
		form.resetFields();
		onFilter('');
	};

	return (
		<Form form={form} layout="inline" onFinish={handleFinish} style={{ gap: '8px 0' }}>
			<Form.Item name="search">
				<Input.Search
					variant="filled"
					placeholder="Search by name, code, or description"
					allowClear
					onSearch={() => form.submit()}
					style={{ width: 320 }}
				/>
			</Form.Item>

			<Form.Item name="discount_type">
				<Select
					variant="filled"
					placeholder="discount type"
					allowClear
					style={{ width: 160 }}
					options={[
						{ value: 'fixed', label: 'fixed' },
						{ value: 'percent', label: 'percent' },
					]}
				/>
			</Form.Item>

			<Form.Item name="status">
				<Select
					variant="filled"
					placeholder="Active"
					allowClear
					style={{ width: 140 }}
					options={[
						{ value: 'active', label: 'Active' },
						{ value: 'inactive', label: 'Inactive' },
					]}
				/>
			</Form.Item>

			<Form.Item name="valid_range">
				<RangePicker variant="filled" placeholder={['Valid from', 'Valid to']} />
			</Form.Item>

			<Form.Item name="created_at">
				<RangePicker variant="filled" placeholder={['Created from', 'Created to']} />
			</Form.Item>

			<Form.Item name="updated_at">
				<RangePicker variant="filled" placeholder={['Updated from', 'Updated to']} />
			</Form.Item>

			<Form.Item style={{ marginLeft: 'auto', marginRight: 0 }}>
				<Space>
					<Button type="primary" htmlType="submit">
						Filter
					</Button>
					<Button onClick={handleReset}>Reset</Button>
				</Space>
			</Form.Item>
		</Form>
	);
}
