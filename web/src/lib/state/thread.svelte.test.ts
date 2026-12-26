import { describe, expect, it } from 'vitest';
import type { DraftStorage } from '#lib/platform/draftStorage.ts';
import { createThreadState } from './thread.svelte.ts';

function memoryStorage(): DraftStorage {
	const map = new Map<string, string>();
	return {
		get length() {
			return map.size;
		},
		key: (i) => Array.from(map.keys())[i] ?? null,
		getItem: (k) => map.get(k) ?? null,
		setItem: (k, v) => {
			map.set(k, v);
		},
		removeItem: (k) => {
			map.delete(k);
		}
	};
}

describe('state/thread', () => {
	it('loads thread, marks unread persona reply read, and clears draft on send', async () => {
		const calls: string[] = [];
		const storage = memoryStorage();
		const state = createThreadState({
			api: <T>(path: string, method = 'GET'): Promise<T> => {
				calls.push(`${method} ${path}`);
				if (path === 'threads/haruka' && method === 'GET') {
					return Promise.resolve({
						state: 'delivered',
						due: null,
						letters: [
							{
								id: '10',
								from: 'persona',
								sent: '2026-12-02T12:15:00Z',
								read: null,
								body: [['こんにちは']],
								photos: [],
								notes: []
							}
						]
					} as T);
				}
				return Promise.resolve(undefined as T);
			},
			nowIso: () => '2026-12-02T12:15:00Z',
			storage
		});

		expect(state.saveDraft(1, 'haruka', '초안 본문')).toBe(true);
		expect(state.hasDraft).toBe(true);
		expect(await state.load('haruka')).toBe(true);
		expect(calls).toEqual(['GET threads/haruka', 'PUT threads/haruka/read/10']);
		expect(state.partnerLocalLabel('2026-12-02T12:15:00Z', 'Europe/London', 'London')).toContain(
			'(-9시간)'
		);
		const sent = await state.sendLetter(1, 'haruka', '새 편지', []);
		expect(sent.ok).toBe(true);
		expect(state.hasDraft).toBe(false);
	});
});
