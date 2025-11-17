import {
	BookOutlined,
	CalendarOutlined,
	CarOutlined,
	DollarOutlined,
	EnvironmentOutlined,
	GiftOutlined,
	HomeOutlined,
	InboxOutlined,
	KeyOutlined,
	MessageOutlined,
	SafetyOutlined,
	TeamOutlined,
	UserOutlined,
	UsergroupAddOutlined,
} from '@ant-design/icons';
import { type MenuProps } from 'antd';
import { lazy, useEffect, useMemo, useState } from 'react';
import { Link, RouterProvider, createBrowserRouter, useLocation } from 'react-router';

import { ErrorBoundary } from '@/components/ErrorBoundary';
import Loadable from '@/components/Loadable';
import { useAuth } from '@/hooks/useAuth';
import BookingLayout from '@/layouts/BookingLayout';
import Dashboard from '@/layouts/Dashboard';
import HeaderOnlyLayout from '@/layouts/HeaderOnlyLayout';
import MainLayout from '@/layouts/MainLayout';
import { AuthProvider } from '@/providers/AuthProvider';
import { BookingProvider, STEP_ROUTES } from '@/providers/BookingProvider';

const HomePage = Loadable(lazy(() => import('@/pages/home/HomePage')));
const LoginPage = Loadable(lazy(() => import('@/pages/login/LoginPage')));
const RegisterPage = Loadable(lazy(() => import('@/pages/register/RegisterPage')));
const FeedbackUserPage = Loadable(lazy(() => import('@/pages/feedbackuser/FeedbackUserPage')));
const ProfilePage = Loadable(lazy(() => import('@/pages/profile/ProfilePage')));
const PaymentTriggerPage = Loadable(lazy(() => import('@/pages/payment-trigger/PaymentTriggerPage')));

const OverviewPage = Loadable(lazy(() => import('@/pages/dashboard/overview/OverviewPage')));
const PassengerPage = Loadable(lazy(() => import('@/pages/dashboard/passengers/PassengerPage')));
const UserPage = Loadable(lazy(() => import('@/pages/dashboard/users/UserPage')));
const RolePage = Loadable(lazy(() => import('@/pages/dashboard/roles/RolePage')));
const PermissionPage = Loadable(lazy(() => import('@/pages/dashboard/permission/PermissionPage')));
const VehiclePage = Loadable(lazy(() => import('@/pages/dashboard/vehicles/VehiclePage')));
const RoutePage = Loadable(lazy(() => import('@/pages/dashboard/routes/RoutePage')));
const StationPage = Loadable(lazy(() => import('@/pages/dashboard/stations/StationPage')));
const BookingPage = Loadable(lazy(() => import('@/pages/dashboard/bookings/BookingPage')));
const StaffPage = Loadable(lazy(() => import('@/pages/dashboard/staff/StaffPage')));
const BaggagePage = Loadable(lazy(() => import('@/pages/dashboard/baggage/baggagePage')));
const PromotionPage = Loadable(lazy(() => import('@/pages/dashboard/promotions/PromotionPage')));
const TripPage = Loadable(lazy(() => import('@/pages/dashboard/trips/TripPage')));
const BaggageLookupPage = Loadable(lazy(() => import('@/pages/dashboard/baggage/baggageLookupPage')));
const FeedbackPage = Loadable(lazy(() => import('@/pages/dashboard/feedback/FeedbackPage')));
const PaymentAdminPage = Loadable(lazy(() => import('@/pages/dashboard/payments/PaymentPage')));

const BookingSearchPage = Loadable(lazy(() => import('@/pages/booking/SearchPage')));
const BookingPassengerDetailsPage = Loadable(lazy(() => import('@/pages/booking/PassengerDetailsPage')));
const BookingSeatSelectionPage = Loadable(lazy(() => import('@/pages/booking/SeatSelectionPage')));
const BookingPaymentPage = Loadable(lazy(() => import('@/pages/booking/PaymentPage')));
const BookingConfirmPage = Loadable(lazy(() => import('@/pages/booking/ConfirmPage')));

const menuItems: MenuProps['items'] = [
	{
		key: '',
		icon: <HomeOutlined />,
		label: <Link to="/dashboard/">Overview</Link>,
	},

	// User Management Section
	{
		key: 'user-management',
		icon: <SafetyOutlined />,
		label: 'User Management',
		children: [
			{
				key: 'users',
				icon: <UserOutlined />,
				label: <Link to="users">Users</Link>,
			},
			{
				key: 'roles',
				icon: <TeamOutlined />,
				label: <Link to="roles">Roles</Link>,
			},
			{
				key: 'permissions',
				icon: <KeyOutlined />,
				label: <Link to="permissions">Permissions</Link>,
			},
		],
	},

	{
		type: 'divider',
	},

	// Customer Management
	{
		key: 'passengers',
		icon: <UserOutlined />,
		label: <Link to="passengers">Passengers</Link>,
	},

	{
		type: 'divider',
	},

	// Transportation Management Section
	{
		key: 'transportation',
		icon: <CarOutlined />,
		label: 'Transportation',
		children: [
			{
				key: 'vehicles',
				icon: <CarOutlined />,
				label: <Link to="vehicles">Vehicles</Link>,
			},
			{
				key: 'routes',
				icon: <EnvironmentOutlined />,
				label: <Link to="routes">Routes</Link>,
			},
			{
				key: 'stations',
				icon: <EnvironmentOutlined />,
				label: <Link to="stations">Stations</Link>,
			},
			{
				key: 'trips',
				icon: <CalendarOutlined />,
				label: <Link to="trips">Trips</Link>,
			},
		],
	},

	{
		type: 'divider',
	},

	// Booking Management
	{
		key: 'bookings',
		icon: <BookOutlined />,
		label: <Link to="bookings">Bookings</Link>,
	},

	{
		key: 'payments',
		icon: <DollarOutlined />,
		label: <Link to="payments">Payments</Link>,
	},

	{
		type: 'divider',
	},

	// Operations Section
	{
		key: 'operations',
		icon: <UsergroupAddOutlined />,
		label: 'Operations',
		children: [
			{
				key: 'staffs',
				icon: <UsergroupAddOutlined />,
				label: <Link to="staffs">Staff</Link>,
			},
			{
				key: 'baggages',
				icon: <InboxOutlined />,
				label: <Link to="baggages">Baggage</Link>,
			},
		],
	},

	{
		type: 'divider',
	},

	// Marketing & Support
	{
		key: 'promotions',
		icon: <GiftOutlined />,
		label: <Link to="promotions">Promotions</Link>,
	},

	{
		key: 'feedback',
		icon: <MessageOutlined />,
		label: <Link to="feedback">Feedback</Link>,
	},
];

const DashboardLayout = () => {
	const location = useLocation();
	const [selectedKeys, setSelectedKeys] = useState<string[]>([]);

	useEffect(() => {
		if (!location.pathname.startsWith('/dashboard')) {
			return;
		}
		const parts = location.pathname.split('/');
		setSelectedKeys([parts[2]]);
	}, [location.pathname]);

	return <Dashboard selectedMenus={selectedKeys} menuItems={menuItems} />;
};

const Routes = () => {
	const { isAuthenticated } = useAuth();

	const router = useMemo(() => {
		const defaultRoutes = [
			{ path: 'login', Component: LoginPage },
			{ path: 'register', Component: RegisterPage },
			{ path: 'payment-trigger', Component: PaymentTriggerPage },
			{ path: STEP_ROUTES['confirmation'], Component: BookingConfirmPage },
			{
				Component: HeaderOnlyLayout,
				children: [{ path: '/', Component: HomePage }],
			},
			{
				Component: MainLayout,
				children: [
					{ path: 'feedback', Component: FeedbackUserPage },
					{ path: 'baggage-lookup', Component: BaggageLookupPage },
					{
						Component: BookingLayout,
						children: [
							{ path: STEP_ROUTES['search'], Component: BookingSearchPage },
							{ path: STEP_ROUTES['passenger-details'], Component: BookingPassengerDetailsPage },
							{ path: STEP_ROUTES['seat-selection'], Component: BookingSeatSelectionPage },
							{ path: STEP_ROUTES['payment'], Component: BookingPaymentPage },
						],
					},
				],
			},
		];

		const authenticatedRoutes = [
			{
				Component: MainLayout,
				children: [{ path: 'profile', Component: ProfilePage }],
			},
			{
				path: 'dashboard',
				Component: DashboardLayout,
				children: [
					{ path: '', Component: OverviewPage },
					{ path: 'users', Component: UserPage },
					{ path: 'roles', Component: RolePage },
					{ path: 'permissions', Component: PermissionPage },
					{ path: 'passengers', Component: PassengerPage },
					{ path: 'vehicles', Component: VehiclePage },
					{ path: 'routes', Component: RoutePage },
					{ path: 'stations', Component: StationPage },
					{ path: 'bookings', Component: BookingPage },
					{ path: 'payments', Component: PaymentAdminPage },
					{ path: 'staffs', Component: StaffPage },
					{ path: 'baggages', Component: BaggagePage },
					{ path: 'promotions', Component: PromotionPage },
					{ path: 'trips', Component: TripPage },
					{ path: 'feedback', Component: FeedbackPage },
				],
			},
		];

		const routes = [...defaultRoutes, ...(isAuthenticated ? authenticatedRoutes : [])];

		return createBrowserRouter([{ ErrorBoundary, children: routes }]);
	}, [isAuthenticated]);

	return <RouterProvider router={router}></RouterProvider>;
};

const App: React.FC = () => {
	return (
		<AuthProvider>
			<BookingProvider>
				<Routes />
			</BookingProvider>
		</AuthProvider>
	);
};

export default App;
