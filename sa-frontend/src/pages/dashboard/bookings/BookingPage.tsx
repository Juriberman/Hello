import { type TableColumnsType, type TableProps, Tag } from 'antd';
import useMessage from 'antd/es/message/useMessage';
import { useEffect } from 'react';

import GenericDataTable, { type RenderForm, createStandardColumns } from '@/components/GenericDataTable';
import { useGenericData } from '@/hooks/useGenericData';
import { bookingService } from '@/services/bookingService';

import { BookingForm } from './BookingForm';
// import { BookingForm } from './BookingForm';
import {
	type BookingDataType,
	type BookingFieldType,
	bookingFetcher,
	mapBookingRecordToBookingField,
} from './booking.table';

const bookingColumns: TableColumnsType<BookingDataType> = [
	{
		title: 'id',
		dataIndex: 'id',
		sorter: true,
		minWidth: 64,
		width: 'max-content',
		fixed: 'left',
	},
	{
		title: 'booker',
		dataIndex: 'user',
		render: (user: BookingDataType['user']) => (
			<div>
				<p style={{ margin: 0, fontWeight: 'bold' }}>{user.name}</p>
				<p style={{ margin: 0, color: 'rgba(0,0,0,0.5)' }}>{user.email}</p>
			</div>
		),
	},
	{
		title: 'route',
		dataIndex: 'route',
		render: (route: BookingDataType['route']) => `${route.origin_name} → ${route.destination_name}`,
	},
	{
		title: 'amount',
		dataIndex: 'final_total',
		minWidth: 80,
		sorter: true,
		render: (finalTotal: BookingDataType['final_total']) => `฿${finalTotal.toFixed(2)}`,
	},
	{
		title: 'status',
		dataIndex: 'status',
		sorter: true,
		render: (status: BookingDataType['status']) => <Tag>{status}</Tag>,
	},
	{
		title: 'payment',
		dataIndex: 'payment',
		render: (payment: BookingDataType['payment']) => <Tag>{payment.status}</Tag>,
	},
	...createStandardColumns<BookingDataType>(),
];

const renderBookingForm: RenderForm<BookingFieldType> = (form, onSubmit, mode) => (
	<BookingForm form={form} onSubmit={onSubmit} mode={mode} />
);

const BookingPage: React.FC = () => {
	const [messageApi, messageContext] = useMessage();
	const { data, loading, error, tableParams, refetch, setSearchTerm, setTableParams } =
		useGenericData(bookingFetcher);

	useEffect(() => {
		if (error) {
			messageApi.open({ type: 'error', content: error });
		}
	}, [error, messageApi]);

	const handleOnRefresh = () => {
		refetch();
	};

	const handleAddBooking = async (values: BookingFieldType) => {
		try {
			const createBookingResult = await bookingService.createBooking({
				trip_id: values.trip_id,
				status: values.status,
				subtotal: values.subtotal,
				discount_total: values.discount_total,
				final_total: values.subtotal - values.discount_total,
			});
			if (!createBookingResult.success) {
				throw new Error(createBookingResult.message);
			}

			messageApi.open({ type: 'success', content: 'booking created successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleEditBooking = async (values: BookingFieldType) => {
		try {
			const updateBookingResult = await bookingService.updateBooking(values.id, {
				trip_id: values.trip_id,
				status: values.status,
				subtotal: values.subtotal,
				discount_total: values.discount_total,
				final_total: values.subtotal - values.discount_total,
			});
			if (!updateBookingResult.success) {
				throw new Error(updateBookingResult.message);
			}

			messageApi.open({ type: 'success', content: 'booking updated successfully' });
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleDeleteBookings = async (ids: React.Key[]) => {
		const validIds = ids.map((ids) => Number(ids)).filter((id) => !isNaN(id));
		try {
			const result = await bookingService.deleteBookings(validIds);
			if (!result.success) {
				throw new Error(result.message);
			}
			refetch();
		} catch (error) {
			console.error(error);
			messageApi.open({
				type: 'error',
				content: error instanceof Error ? error.message : 'an unexpected error occurred',
			});
		}
	};

	const handleOnSeach = (term: string) => {
		setSearchTerm(term);
	};

	const handleTableChange: TableProps<BookingDataType>['onChange'] = (pagination, _, sorter) => {
		setTableParams({
			pagination,
			sortOrder: Array.isArray(sorter) ? undefined : sorter.order,
			sortField: Array.isArray(sorter) ? undefined : sorter.field,
		});
	};

	return (
		<>
			{messageContext}
			<GenericDataTable<BookingFieldType, BookingDataType>
				title="model / bookings"
				data={data || []}
				loading={loading}
				columns={bookingColumns}
				renderForm={renderBookingForm}
				searchPlaceholder="search expression like created_at > '2025-01-01'"
				mapRecordToField={mapBookingRecordToBookingField}
				onAdd={handleAddBooking}
				onEdit={handleEditBooking}
				onDelete={handleDeleteBookings}
				onSearch={handleOnSeach}
				onChange={handleTableChange}
				onRefresh={handleOnRefresh}
				pagination={tableParams.pagination}
			/>
		</>
	);
};

export default BookingPage;
