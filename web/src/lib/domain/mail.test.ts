import { describe, expect, it } from 'vitest';
import {
	filterNotifications,
	filterPoolPeople,
	formatArrivalLabel,
	formatLocalTime,
	formatTimeDiffFromSeoul,
	joinSentenceSpace,
	normalizeProfile,
	noteKindBadge,
	type Penpal,
	validateProfileInterests
} from './mail.ts';

const samplePeople: Penpal[] = [
	{
		id: 'haruka',
		name: 'はるか',
		city: '도쿄',
		zone: 'Asia/Tokyo',
		distance: 1150,
		pace: '반나절~하루',
		language: 'ja',
		status: '퇴근길 편의점',
		traits: ['담백함', '반말'],
		about: '소개',
		favourite: false
	},
	{
		id: 'sam',
		name: 'Sam',
		city: 'London',
		zone: 'Europe/London',
		distance: 8860,
		pace: '하루~이틀',
		language: 'en',
		status: 'Rainy afternoon',
		traits: ['장난기'],
		about: 'About',
		favourite: true
	}
];

describe('domain/mail', () => {
	it('computes explicit-timestamp local time and Seoul offset including DST', () => {
		expect(formatLocalTime('Asia/Tokyo', '2026-12-02T12:15:00Z')).toBe('21:15');
		expect(formatTimeDiffFromSeoul('Asia/Tokyo', '2026-12-02T12:15:00Z')).toBe('시차 없음');
		expect(formatTimeDiffFromSeoul('Europe/London', '2026-12-02T12:15:00Z')).toBe('-9시간');
		expect(formatTimeDiffFromSeoul('Europe/London', '2026-07-02T12:15:00Z')).toBe('-8시간');
	});

	it('filters pool people by language and all selected traits', () => {
		expect(filterPoolPeople(samplePeople, 'all', []).map((p) => p.id)).toEqual(['haruka', 'sam']);
		expect(filterPoolPeople(samplePeople, 'ja', ['담백함']).map((p) => p.id)).toEqual(['haruka']);
		expect(filterPoolPeople(samplePeople, 'ja', ['장난기'])).toEqual([]);
	});

	it('normalizes profiles, validates interest limits, and maps semantic note badges', () => {
		expect(normalizeProfile({ handle: 'hana' }).interests).toEqual([]);
		expect(validateProfileInterests(['독서'], '요리').nextInterests).toEqual(['독서', '요리']);
		expect(validateProfileInterests(Array(20).fill('a'), 'b').error).not.toBe('');
		expect(noteKindBadge('correction')).toEqual({ label: '표현 다듬기', tone: 'accent' });
		expect(noteKindBadge('nuance')).toEqual({ label: '어감 노트', tone: 'info' });
		expect(joinSentenceSpace('おはよう。', 'ja')).toBe('');
		expect(joinSentenceSpace('おはよう…', 'ja')).toBe(' ');
		expect(joinSentenceSpace('Hello.', 'en')).toBe(' ');
	});

	it('filters unread notices and formats arrival labels', () => {
		const items = [
			{
				id: '1',
				read: true,
				kind: 'delivered',
				persona: 'haruka',
				created: '2026-12-02T00:00:00Z'
			},
			{ id: '2', read: false, kind: 'delayed', persona: 'sam', created: '2026-12-02T01:00:00Z' }
		];
		expect(filterNotifications(items, 'unread').map((n) => n.id)).toEqual(['2']);
		expect(
			formatArrivalLabel({
				personaId: 'sam',
				name: 'Sam',
				preview: '',
				unread: 0,
				state: 'delayed'
			})
		).toBe('답장이 평소보다 조금 늦어지고 있어요');
	});
});
