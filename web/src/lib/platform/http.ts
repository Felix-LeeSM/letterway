export class ApiError extends Error {
	readonly status: number;

	constructor(status: number, message = '요청을 완료하지 못했어요.') {
		super(message);
		this.name = 'ApiError';
		this.status = status;
	}
}

export type HttpTransport = <T>(path: string, method?: string, body?: unknown) => Promise<T>;

export async function httpRequest<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
	const form = body instanceof FormData;
	const response = await fetch(`/api/${path}`, {
		method,
		credentials: 'same-origin',
		cache: 'no-store',
		redirect: 'error',
		headers: body !== undefined && !form ? { 'Content-Type': 'application/json' } : {},
		body: form ? body : JSON.stringify(body)
	});
	if (!response.ok) {
		throw new ApiError(response.status);
	}
	return response.status === 204 ? (undefined as T) : response.json();
}
