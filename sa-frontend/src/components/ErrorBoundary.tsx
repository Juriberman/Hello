import { Result } from 'antd';
import { NavLink, isRouteErrorResponse, useRouteError } from 'react-router';

export const ErrorBoundary = () => {
	const error = useRouteError();
	let message = 'Oops!';
	let details = 'An unexpected error occurred.';
	let stack: string | undefined;

	if (isRouteErrorResponse(error)) {
		message = error.status === 404 ? '404' : 'Error';
		details = error.status === 404 ? 'The requested page could not be found.' : error.statusText || details;
		const status =
			error.status === 403 || error.status === 404 || error.status === 500 ? error.status : 500;

		return (
			<Result
				status={status}
				title={message}
				subTitle={details}
				extra={
					<NavLink to="/" type="primary">
						Back Home
					</NavLink>
				}
			/>
		);
	}

	if (import.meta.env.DEV && error && error instanceof Error) {
		details = error.message;
		stack = error.stack;
	}

	return (
		<main id="error-page" style={{ padding: 16 }}>
			<h1>{message}</h1>
			<p>{details}</p>
			{stack && (
				<pre>
					<code>{stack}</code>
				</pre>
			)}
		</main>
	);
};
