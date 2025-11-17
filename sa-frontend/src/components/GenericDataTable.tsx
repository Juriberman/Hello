import {
	ArrowRightOutlined,
	EllipsisOutlined,
	PlusOutlined,
	ReloadOutlined,
	SearchOutlined,
} from '@ant-design/icons';
import { Button, Checkbox, Flex, Form, Input, Popover, Table } from 'antd';
import type { CheckboxOptionType, FormInstance, TableColumnsType, TableProps } from 'antd';
import type { FieldData } from 'rc-field-form/es/interface';
import { createContext, useContext, useMemo, useState } from 'react';

import Panel from './Panel';
import './db-table.css';

// Types
interface BaseDataType {
	key: React.Key;
	id: number | string;
	created_at?: number;
	updated_at?: number;
}

export type FormMode = 'create' | 'edit';

export type RenderForm<FieldType> = (
	form: FormInstance<FieldType>,
	onSubmit: (values: FieldType) => void,
	mode: FormMode,
) => React.ReactNode;

export type RenderFilter = (onFilter: (filter: string) => void) => React.ReactNode;

export type RenderFormProps<FieldType> = {
	form: FormInstance<FieldType>;
	onSubmit: (values: FieldType) => void;
	mode: FormMode;
};

export type MapRecordToField<FieldType, RecordType> = (record: RecordType) => FieldData<FieldType>[];

export interface GenericDataTableProps<FieldType, RecordType extends BaseDataType> {
	title?: React.ReactNode;
	data: RecordType[];
	columns: TableColumnsType<RecordType>;
	renderForm?: RenderForm<FieldType>;
	renderFilter?: RenderFilter;
	loading?: boolean;
	mapRecordToField?: MapRecordToField<FieldType, RecordType>;
	onAdd?: (values: FieldType) => Promise<unknown> | unknown;
	onEdit?: (values: FieldType, record: RecordType) => Promise<unknown> | unknown;
	onDelete?: (ids: React.Key[]) => Promise<unknown> | unknown;
	onSearch?: (searchTerm: string) => Promise<unknown> | unknown;
	onRefresh?: () => Promise<unknown> | unknown;
	pagination?: TableProps<RecordType>['pagination'];
	onChange?: TableProps<RecordType>['onChange'];
	searchPlaceholder?: string;
	showAddButton?: boolean;
}

interface ColumnVisibilityContextType {
	options: CheckboxOptionType[];
	checkedList: string[];
	setCheckedList: (value: string[]) => void;
}

const ColumnVisibilityContext = createContext<ColumnVisibilityContextType>({
	options: [],
	checkedList: [],
	setCheckedList: () => {},
});

// Utility functions
const formatters = {
	date: new Intl.DateTimeFormat(undefined, {
		year: 'numeric',
		month: '2-digit',
		day: '2-digit',
	}),
	time: new Intl.DateTimeFormat(undefined, {
		second: '2-digit',
		minute: '2-digit',
		hour: '2-digit',
	}),
};

const renderDateTime = (timestamp: number) => {
	if (!timestamp) return null;
	return (
		<div className="db-datetime">
			<div className="db-date">{formatters.date.format(timestamp)}</div>
			<div className="db-time">{formatters.time.format(timestamp)}</div>
		</div>
	);
};

const getRowKey = (record: BaseDataType) => record.id;

const ColumnVisibilityToggle = () => {
	const { options, checkedList, setCheckedList } = useContext(ColumnVisibilityContext);

	const content = (
		<Checkbox.Group
			onChange={(value) => setCheckedList(value as string[])}
			value={checkedList}
			options={options}
			style={{ flexDirection: 'column', gap: 4 }}
		/>
	);

	return (
		<Popover
			content={content}
			trigger="click"
			placement="bottomRight"
			title="column toggles"
			classNames={{ root: 'db-popover' }}
		>
			<Button size="small" icon={<EllipsisOutlined />} variant="filled" color="default" shape="circle" />
		</Popover>
	);
};

// eslint-disable-next-line react-refresh/only-export-components
export const createStandardColumns = <RecordType extends BaseDataType>(): Partial<
	TableColumnsType<RecordType>[0]
>[] => [
	{
		title: 'created',
		dataIndex: 'created_at',
		sorter: true,
		render: renderDateTime,
		className: 'db-datetime-column-heading',
		width: 120,
	},
	{
		title: 'updated',
		dataIndex: 'updated_at',
		sorter: true,
		render: renderDateTime,
		className: 'db-datetime-column-heading',
		width: 120,
	},
	{
		width: 64,
		title: () => <ColumnVisibilityToggle />,
		fixed: 'right',
		render: () => <ArrowRightOutlined />,
	},
];

type DataTableWithVisibilityProps<RecordType extends BaseDataType> = TableProps<RecordType>;

const DataTableWithVisibility = <RecordType extends BaseDataType>({
	columns = [],
	...tableProps
}: DataTableWithVisibilityProps<RecordType>) => {
	const [defaultCheckedList] = useState(() =>
		columns.filter((col) => typeof col.title === 'string').map((col) => col.title as string),
	);
	const [checkedList, setCheckedList] = useState(defaultCheckedList);

	const options: CheckboxOptionType[] = useMemo(
		() =>
			columns
				.filter((col) => typeof col.title === 'string')
				.map((col) => ({ label: col.title as string, value: col.title as string })),
		[columns],
	);

	const contextValue = useMemo(
		() => ({
			options,
			checkedList,
			setCheckedList,
		}),
		[options, checkedList, setCheckedList],
	);

	const visibleColumns = useMemo(
		() =>
			columns.map((column) => ({
				...column,
				hidden: typeof column.title === 'string' && !checkedList.includes(column.title as string),
			})),
		[columns, checkedList],
	);

	return (
		<ColumnVisibilityContext.Provider value={contextValue}>
			<Table<RecordType>
				{...tableProps}
				columns={visibleColumns}
				rowKey={getRowKey}
				scroll={{ y: '100%', x: 'max-content' }}
			/>
		</ColumnVisibilityContext.Provider>
	);
};

const GenericDataTable = <FieldType, RecordType extends BaseDataType>({
	title,
	data,
	columns,
	renderForm,
	renderFilter,
	loading = false,
	mapRecordToField,
	onAdd,
	onEdit,
	onDelete,
	onSearch,
	onRefresh,
	onChange,
	pagination,
	searchPlaceholder = 'Search...',
	showAddButton = true,
}: GenericDataTableProps<FieldType, RecordType>) => {
	const [isPanelOpen, setIsPanelOpen] = useState(false);
	const [selectedRowKeys, setSelectedRowKeys] = useState<React.Key[]>([]);
	const [formMode, setFormMode] = useState<FormMode>('create');
	const [currentRecord, setCurrentRecord] = useState<RecordType | null>(null);
	const [useAdvanceFilter, setUseAdvanceFilter] = useState(false);
	const [form] = Form.useForm<FieldType>();

	const openPanel = (record: RecordType | null) => {
		if (record) {
			// Edit mode
			if (!onEdit || !mapRecordToField) return;

			setFormMode('edit');
			setCurrentRecord(record);
			const fields = mapRecordToField(record);
			form.setFields(fields);
		} else {
			// Create mode
			if (!onAdd) return;

			setFormMode('create');
			setCurrentRecord(null);
			form.resetFields();
		}
		setIsPanelOpen(true);
	};

	const closePanel = () => {
		setIsPanelOpen(false);
		setCurrentRecord(null);
		form.resetFields();
	};

	const handleFormSubmit = async (values: FieldType) => {
		try {
			if (formMode === 'create' && onAdd) {
				await onAdd(values);
			} else if (formMode === 'edit' && onEdit && currentRecord) {
				await onEdit(values, currentRecord);
			}
			closePanel();
		} catch (error) {
			console.error('Form submission error:', error);
		}
	};

	const handleRefresh = async () => {
		if (onRefresh) {
			await onRefresh();
		}
	};

	const handleDeleteSelected = async () => {
		if (onDelete && selectedRowKeys.length > 0) {
			await onDelete(selectedRowKeys);
			setSelectedRowKeys([]);
		}
	};

	const handleSearch = (value: string) => {
		if (onSearch) {
			onSearch(value.trim());
		}
	};

	const handleSelectionChange = (newSelectedRowKeys: React.Key[]) => {
		setSelectedRowKeys(newSelectedRowKeys);
	};

	const rowSelection = onDelete
		? {
				selectedRowKeys,
				onChange: handleSelectionChange,
			}
		: undefined;

	const hasSelectedRows = selectedRowKeys.length > 0;

	const getRowProps = (record: RecordType) =>
		onEdit
			? {
					style: { cursor: 'pointer' },
					onClick: () => openPanel(record),
				}
			: {};

	return (
		<Flex gap="middle" vertical style={{ position: 'relative', height: '100%' }}>
			<Flex gap="middle" align="center">
				{title && <h2 style={{ margin: 0 }}>{title}</h2>}

				<Button
					type="primary"
					shape="circle"
					icon={<ReloadOutlined />}
					onClick={handleRefresh}
					disabled={loading}
					loading={loading}
					title="Refresh data"
				/>

				<div style={{ marginInlineStart: 'auto' }}></div>

				{onSearch && renderFilter && (
					<Checkbox onChange={() => setUseAdvanceFilter((e) => !e)}>use advance filter</Checkbox>
				)}

				{onAdd && showAddButton && (
					<Button type="primary" onClick={() => openPanel(null)} icon={<PlusOutlined />}>
						New
					</Button>
				)}
			</Flex>

			{onSearch &&
				(renderFilter && !useAdvanceFilter ? (
					renderFilter(handleSearch)
				) : (
					<Input
						placeholder={searchPlaceholder}
						variant="filled"
						prefix={<SearchOutlined />}
						onPressEnter={(e) => {
							const target = e.target as HTMLInputElement;
							handleSearch(target.value);
						}}
						allowClear
					/>
				))}

			<div className="db-table" style={{ flex: 1, overflow: 'hidden' }}>
				<DataTableWithVisibility<RecordType>
					rowSelection={rowSelection}
					columns={columns}
					dataSource={data}
					loading={loading}
					onRow={getRowProps}
					onChange={onChange}
					pagination={pagination}
				/>
			</div>

			{hasSelectedRows && (
				<div className="db-bulkbar">
					<span>{`Selected ${selectedRowKeys.length} item${selectedRowKeys.length === 1 ? '' : 's'}`}</span>

					<Button onClick={() => setSelectedRowKeys([])} size="small" variant="filled">
						Clear Selection
					</Button>

					<div style={{ flex: '1 1 auto' }} />

					<Button
						onClick={handleDeleteSelected}
						color="red"
						size="small"
						variant="filled"
						disabled={loading}
					>
						Delete Selected
					</Button>
				</div>
			)}

			<Panel
				open={isPanelOpen}
				onClose={closePanel}
				onSubmit={() => form.submit()}
				title={formMode === 'create' ? 'Create New Item' : 'Edit Item'}
			>
				{renderForm ? renderForm(form, handleFormSubmit, formMode) : <div>No form provided</div>}
			</Panel>
		</Flex>
	);
};

export default GenericDataTable;
