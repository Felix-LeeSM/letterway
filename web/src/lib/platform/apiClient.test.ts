import { describe, expect, it } from 'vitest';
import { createApiClient } from './apiClient.ts';

describe('platform/apiClient', () => {
	it('encodes path segments and maps domain methods to HTTP verbs', async () => {
		const calls: { path: string; method: string; body: unknown }[] = [];
		const client = createApiClient(<T>(path: string, method = 'GET', body?: unknown) => {
			calls.push({ path, method, body });
			return Promise.resolve(undefined as T);
		});

		await client.mail.setFavourite('haruka/1', true);
		await client.mail.setFavourite('haruka/1', false);
		await client.notes.setSaved('n/2', true);
		await client.admin.updateSettings({ limit: 500, models: ['gemini-helium'], paused: false });
		await client.admin.setPersonaPaused('sam', true);
		await client.admin.retryReplyJob('42');

		expect(calls).toEqual([
			{ path: 'people/haruka%2F1/favourite', method: 'PUT', body: undefined },
			{ path: 'people/haruka%2F1/favourite', method: 'DELETE', body: undefined },
			{ path: 'notes/n%2F2', method: 'PUT', body: undefined },
			{
				path: 'admin/settings',
				method: 'PATCH',
				body: { limit: 500, models: ['gemini-helium'], paused: false }
			},
			{ path: 'admin/world/sam/pause', method: 'PATCH', body: { paused: true } },
			{ path: 'admin/reply-jobs/42/retry', method: 'POST', body: undefined }
		]);
	});

	it('packages letter text and photos into FormData inside mail.sendLetter', async () => {
		let captured: { path: string; method: string; body: unknown } | undefined;
		const client = createApiClient(<T>(path: string, method = 'GET', body?: unknown) => {
			captured = { path, method, body };
			return Promise.resolve(undefined as T);
		});

		const photo = new Blob(['img'], { type: 'image/jpeg' });
		await client.mail.sendLetter('haruka', 'hello', [photo]);

		expect(captured?.path).toBe('threads/haruka');
		expect(captured?.method).toBe('POST');
		expect(captured?.body).toBeInstanceOf(FormData);
		const form = captured?.body as FormData;
		expect(form.get('text')).toBeInstanceOf(Blob);
		expect(form.getAll('photos')).toHaveLength(1);
	});
});
