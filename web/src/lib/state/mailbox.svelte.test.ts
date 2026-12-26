import { describe, expect, it } from 'vitest';
import { createMailboxState } from './mailbox.svelte.ts';

describe('state/mailbox', () => {
	it('loads session, inbox, people, and derives unread counts with injected fakes', async () => {
		const notices: string[] = [];
		const state = createMailboxState({
			api: <T>(path: string): Promise<T> => {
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
			},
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

	it('updates favourite state and reports toast message on success', async () => {
		const notices: string[] = [];
		const calls: string[] = [];
		const state = createMailboxState({
			api: <T>(path: string, method = 'GET'): Promise<T> => {
				calls.push(`${method} ${path}`);
				return Promise.resolve(undefined as T);
			},
			passkey: () => Promise.resolve({ id: 1, admin: false }),
			nowIso: () => '2026-12-02T12:15:00Z',
			takeInvite: () => '',
			isFileProtocol: () => false,
			storage: null,
			notify: (msg) => notices.push(msg)
		});

		const person = {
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
		};
		await state.toggleFavourite(person);
		expect(calls).toEqual(['PUT people/haruka/favourite']);
		expect(person.favourite).toBe(true);
		expect(notices).toEqual(['즐겨찾기에 담았어요']);
	});
});
