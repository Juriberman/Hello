import { type TableColumnsType, type TableProps, Tag } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, { createStandardColumns } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';

import {
	type PaymentDataType,
	type PaymentFieldType,
	mapPaymentRecordToPaymentField,
	paymentFetcher,
} from './payment.table';

const PaymentStatusTag: React.FC<{ status: PaymentDataType['payment_status'] }> = ({ status }) => {
	switch (status) {
		case 'PAID':
			return <Tag color="green">PAID</Tag>;
		case 'PENDING':
			return <Tag color="gold">PENDING</Tag>;
		case 'FAILED':
			return <Tag color="red">FAILED</Tag>;
		default:
			return <Tag>{status}</Tag>;
	}
};

const columns: TableColumnsType<PaymentDataType> = [
	{ title: 'ID', dataIndex: 'id', key: 'id', width: 80, sorter: true },
	{ title: 'Booking', dataIndex: 'booking_id', key: 'booking_id', width: 100, sorter: true },
	{
		title: 'Amount (THB)',
		dataIndex: 'amount',
		key: 'amount',
		width: 140,
		sorter: true,
		render: (v: number) =>
			`฿${v.toLocaleString('th-TH', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`,
	},
	{
		title: 'Status',
		dataIndex: 'payment_status',
		key: 'payment_status',
		width: 120,
		filters: [
			{ text: 'PENDING', value: 'PENDING' },
			{ text: 'PAID', value: 'PAID' },
			{ text: 'CANCEL', value: 'CANCEL' },
			{ text: 'FAILED', value: 'FAILED' },
		],
		render: (_, r) => <PaymentStatusTag status={r.payment_status} />,
	},
	...createStandardColumns<PaymentDataType>(),
];

const PaymentPage: React.FC = () => {
	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData<PaymentDataType[]>(paymentFetcher);

	useEffect(() => {
		console.log('[PaymentPage] data:', data);
		console.log('[PaymentPage] tableParams:', tableParams);
	}, [data, tableParams]);

	const [messageApi, messageContext] = useMessage();

	useEffect(() => {
		if (error) messageApi.error(error);
	}, [error, messageApi]);

	const handleRefresh = async () => refetch();

	const handleSearch = async (term: string) => {
		setSearchTerm(term);
	};

	const handleTableChange: TableProps<PaymentDataType>['onChange'] = (pagination, _filters, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : (sorter.field as string | undefined),
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<PaymentFieldType, PaymentDataType>
				title="model / payments"
				data={data || []}
				loading={loading}
				columns={columns}
				mapRecordToField={mapPaymentRecordToPaymentField}
				onRefresh={handleRefresh}
				onSearch={handleSearch}
				searchPlaceholder="search expression e.g. payment_status = 'PENDING'"
				pagination={tableParams.pagination}
				onChange={handleTableChange}
				showAddButton={false}
			/>
		</>
	);
};

export default PaymentPage;
