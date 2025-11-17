import axios, { AxiosError, type AxiosInstance, type AxiosRequestConfig, type AxiosResponse } from 'axios';

import type { ApiResponse } from '@/types';
import { storage } from '@/utils/storage';

export interface ApiClientConfig {
	baseURL?: string;
	timeout?: number;
	headers?: Record<string, string>;
}

// Singleton ApiClient
export class ApiClient {
	private static instance: ApiClient;
	private axiosInstance: AxiosInstance;
	private readonly baseURL: string;

	private constructor(config: ApiClientConfig = {}) {
		this.baseURL = config.baseURL || import.meta.env.VITE_API_BASE_URL || getDefaultBaseUrl();

		this.axiosInstance = axios.create({
			baseURL: this.baseURL,
			timeout: config.timeout || 10000,
			headers: {
				'Content-Type': 'application/json',
				...config.headers,
			},
		});

		this.setupInterceptors();
	}

	public static getInstance(config?: ApiClientConfig): ApiClient {
		if (!ApiClient.instance) {
			ApiClient.instance = new ApiClient(config);
		}
		return ApiClient.instance;
	}

	public getAxiosInstance(): AxiosInstance {
		return this.axiosInstance;
	}

	private setupInterceptors(): void {
		// inject authorization token from storage
		this.axiosInstance.interceptors.request.use(
			(config) => {
				const token = storage.getToken();
				if (token) {
					config.headers.Authorization = `Bearer ${token}`;
				}
				return config;
			},
			(error) => {
				return Promise.reject(error);
			},
		);

		this.axiosInstance.interceptors.response.use(
			(response) => response,
			(error) => {
				// Don't transform the error here, let services handle it
				return Promise.reject(error);
			},
		);
	}

	// eslint-disable-next-line @typescript-eslint/no-explicit-any
	private async handleError(error: AxiosError): Promise<ApiResponse<any>> {
		// If there's a response from the server, return it
		if (error.response?.data) {
			return error.response.data as ApiResponse<unknown>;
		}

		// Handle different types of errors
		if (error.code === 'ECONNABORTED') {
			return {
				success: false,
				error: 'REQUEST_TIMEOUT',
				message: 'The request took too long. Please try again.',
			};
		}

		if (error.code === 'ERR_NETWORK') {
			return {
				success: false,
				error: 'NETWORK_ERROR',
				message: 'Unable to connect to server. Please check your connection.',
			};
		}

		if (error.response?.status === 401) {
			return {
				success: false,
				error: 'UNAUTHORIZED',
				message: 'Your session has expired. Please log in again.',
			};
		}

		if (error.response?.status === 403) {
			return {
				success: false,
				error: 'FORBIDDEN',
				message: 'You do not have permission to perform this action.',
			};
		}

		if (error.response?.status === 404) {
			return {
				success: false,
				error: 'NOT_FOUND',
				message: 'The requested resource was not found.',
			};
		}

		if (error.response?.status === 500) {
			return {
				success: false,
				error: 'SERVER_ERROR',
				message: 'Internal server error. Please try again later.',
			};
		}

		// Fallback for unexpected errors
		return {
			success: false,
			error: 'UNKNOWN_ERROR',
			message: 'An unexpected error occurred. Please try again.',
		};
	}

	// Generic HTTP methods
	public async get<T>(url: string, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
		try {
			const response: AxiosResponse<ApiResponse<T>> = await this.axiosInstance.get(url, config);
			return response.data;
		} catch (error) {
			return this.handleError(error as AxiosError);
		}
	}

	public async post<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
		try {
			const response: AxiosResponse<ApiResponse<T>> = await this.axiosInstance.post(url, data, config);
			return response.data;
		} catch (error) {
			return this.handleError(error as AxiosError);
		}
	}

	public async put<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
		try {
			const response: AxiosResponse<ApiResponse<T>> = await this.axiosInstance.put(url, data, config);
			return response.data;
		} catch (error) {
			return this.handleError(error as AxiosError);
		}
	}

	public async patch<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<ApiResponse<T>> {
		try {
			const response: AxiosResponse<ApiResponse<T>> = await this.axiosInstance.patch(url, data, config);
			return response.data;
		} catch (error) {
			return this.handleError(error as AxiosError);
		}
	}

	public async delete<T>(
		url: string,
		data?: unknown,
		config?: AxiosRequestConfig,
	): Promise<ApiResponse<T>> {
		try {
			const response: AxiosResponse<ApiResponse<T>> = await this.axiosInstance.delete(url, {
				...config,
				data: data,
			});
			return response.data;
		} catch (error) {
			return this.handleError(error as AxiosError);
		}
	}

	// Get current base URL
	public getBaseURL(): string {
		return this.baseURL;
	}

	// Add request interceptor
	public addRequestInterceptor(
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		onFulfilled?: (config: unknown) => any,
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		onRejected?: (error: unknown) => any,
	): number {
		return this.axiosInstance.interceptors.request.use(onFulfilled, onRejected);
	}

	// Add response interceptor
	public addResponseInterceptor(
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		onFulfilled?: (response: unknown) => any,
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		onRejected?: (error: unknown) => any,
	): number {
		return this.axiosInstance.interceptors.response.use(onFulfilled, onRejected);
	}

	// Remove interceptor
	public removeInterceptor(type: 'request' | 'response', interceptorId: number): void {
		if (type === 'request') {
			this.axiosInstance.interceptors.request.eject(interceptorId);
		} else {
			this.axiosInstance.interceptors.response.eject(interceptorId);
		}
	}
}

const getDefaultBaseUrl = () => window.location.protocol + '//' + window.location.hostname + ':8080';
