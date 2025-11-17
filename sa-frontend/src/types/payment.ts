export type PaymentStatus = 'PENDING' | 'PAID' | 'FAILED' | 'CANCELLED';
export type PaymentMethod = 'qr_kbank' | 'qr_bbl' | 'qr_wallet' | 'cash' | 'transfer';

export interface Payment {
	id: number;
	booking_id: number;
	amount: number;
	method?: PaymentMethod;
	payment_status: PaymentStatus;
	note?: string;
	created_at: number;
	updated_at: number;
}

export interface CreatePaymentPayload {
	amount?: number;
	method?: PaymentMethod;
	note?: string;
}

export interface UpdatePaymentPayload {
	payment_status?: PaymentStatus;
	amount?: number;
	method?: PaymentMethod;
	note?: string;
}
