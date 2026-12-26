import { describe, expect, it } from 'vitest';
import { createApiClient } from '#lib/platform/apiClient.ts';
import { createMailboxState } from './mailbox.svelte.ts';

describe('state/mailbox', () => {
	it('loads session, inbox, people, and derives unread counts with injected fakes', async () => {
		const notices: string[] = [];
		const client = createApiClient(<T>(path: string): Promise<T> => {
			if (path === 'session') {
				return Promise.resolve({ id: 1, admin: false } as T);
			}
			if (path === 'people') {
				return Promise.resolve([
					{
						id: 'haruka',
						name: 'はるか',
						city: '도쿄',
						zone: 'Asia/Tokyo',
						distance: 1150,
						pace: '반나절~하루',
						language: 'ja',
						status: '퇴근길',
						traits: ['담백함'],
						about: '',
						favourite: false
					}
				] as T);
			}
			if (path === 'inbox') {
				return Promise.resolve([
					{
						personaId: 'haruka',
						name: 'はるか',
						preview: 'おはよう',
						unread: 2,
						state: 'delivered',
						city: '도쿄',
						language: 'ja',
						zone: 'Asia/Tokyo',
						lastAt: '2026-12-02T12:15:00Z'
					}
				] as T);
			}
			if (path === 'notifications') {
				return Promise.resolve({ unread: 1 } as T);
			}
			return Promise.resolve({ interests: ['독서'] } as T);
		});
		const state = createMailboxState({
			client,
			passkey: () => Promise.resolve({ id: 1, admin: false }),
			nowIso: () => '2026-12-02T12:15:00Z',
			takeInvite: () => '',
			isFileProtocol: () => false,
			storage: null,
			notify: (msg) => notices.push(msg)
		});

		await state.init();
		expect(state.ready).toBe(true);
		expect(state.account).toEqual({ id: 1, admin: false });
		expect(state.unreadThreads).toBe(1);
		expect(state.inboxCards[0].isUnread).toBe(true);
		expect(state.inboxCards[0].cityTime).toBe('일본어 · 도쿄 21:15');
		expect(state.showBottomNav).toBe(true);
		expect(notices).toEqual([]);
	});

	it('updates favourite state on the owned people list without mutating the input object', async () => {
		const notices: string[] = [];
		const client = createApiClient(<T>(path: string, method = 'GET'): Promise<T> => {
			if (path === 'people') {
				return Promise.resolve([
					{
						id: 'haruka',
						name: 'はるか',
						city: '도쿄',
						zone: 'Asia/Tokyo',
						distance: 1150,
						pace: '반나절~하루',
						language: 'ja',
						status: '',
						traits: [],
						about: '',
						favourite: false
					}
				] as T);
			}
			if (path === 'inbox') {
				return Promise.resolve([] as T);
			}
			if (path === 'notifications') {
				return Promise.resolve({ unread: 0 } as T);
			}
			if (path === 'people/haruka/favourite' && method === 'PUT') {
				return Promise.resolve(undefined as T);
			}
			return Promise.resolve(null as T);
		});
		const state = createMailboxState({
			client,
			passkey: () => Promise.resolve({ id: 1, admin: false }),
			nowIso: () => '2026-12-02T12:15:00Z',
			takeInvite: () => '',
			isFileProtocol: () => false,
			storage: null,
			notify: (msg) => notices.push(msg)
		});

		await state.load();
		const original = state.people[0];
		await state.toggleFavourite(original);
		expect(original.favourite).toBe(false);
		expect(state.people[0].favourite).toBe(true);
		expect(notices).toEqual(['즐겨찾기에 담았어요']);
	});
});
