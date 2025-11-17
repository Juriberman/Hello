import type { MapRecordToField } from '@/components/GenericDataTable';
import type { FetchFunction } from '@/hooks/useGenericData';
import { paymentService } from '@/services/paymentService';
import type { Payment } from '@/types/payment';

export type PaymentFieldType = {
	_?: never;
};

export type PaymentDataType = {
	key: React.Key;
	id: number;
	booking_id: number;
	amount: number;
	payment_status: Payment['payment_status'];
	created_at: number;
	updated_at: number;
};

export const mapPaymentRecordToPaymentField: MapRecordToField<PaymentFieldType, PaymentDataType> = () => {
	return [];
};

export const paymentFetcher: FetchFunction<PaymentDataType[]> = async (option, signal) => {
	const result = await paymentService.getPayments(option, signal);
	if (!result?.success) return;

	const rows: PaymentDataType[] = result.data.records.map((e) => ({
		key: e.id,
		id: e.id,
		booking_id: e.booking_id,
		amount: e.amount,
		payment_status: e.payment_status,
		created_at: new Date(e.created_at).valueOf(),
		updated_at: new Date(e.updated_at).valueOf(),
	}));

	return { data: rows, total: result.data.pagination.total };
};
