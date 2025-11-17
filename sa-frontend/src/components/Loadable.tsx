import { LoadingOutlined } from '@ant-design/icons';
import { type ComponentType, Suspense } from 'react';

const loaderStyle: React.CSSProperties = {
	position: 'fixed',
	top: '50%',
	left: '50%',
	zIndex: 2000,
	width: '100%',
	height: '100%',
};

const Loader: React.FC = () => (
	<div style={loaderStyle}>
		<LoadingOutlined style={{ fontSize: 100, color: '#180731' }} spin />
	</div>
);

const Loadable =
	<P extends object>(Component: ComponentType<P>): ComponentType<P> =>
	(props: P) => (
		<Suspense fallback={<Loader />}>
			<Component {...props} />
		</Suspense>
	);

export default Loadable;
