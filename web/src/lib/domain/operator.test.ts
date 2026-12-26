import { describe, expect, it } from 'vitest';
import {
	type AdminCall,
	callsInMonth,
	computeDailyCounts,
	cyclePercent,
	densityMeta,
	filterAuditCalls,
	formatUsd,
	projectBudgetGauge,
	summarizeCalls
} from './operator.ts';

const baseCalls: AdminCall[] = [
	{
		id: '1',
		time: '2026-12-02T10:00:00Z',
		catchup: false,
		letters: 1,
		purpose: 'reply',
		reason: 'reply_batch',
		status: 'settled',
		persona: 'haruka',
		user: '1',
		name: '테스트',
		handle: 'tester',
		model: 'gemini-helium',
		ref: 10,
		error: null,
		input: 1000,
		output: 200,
		thinking: 50,
		cost: 250_000,
		reserved: 300_000,
		latency: 1200,
		attempt: 1,
		photos: 0
	},
	{
		id: '2',
		time: '2026-11-30T23:59:59Z',
		catchup: false,
		letters: 0,
		purpose: 'world_tick',
		reason: 'world_tick_scheduled',
		status: 'reserved',
		persona: 'sam',
		user: null,
		name: null,
		handle: null,
		model: 'gemini-helium',
		ref: 11,
		error: null,
		input: null,
		output: null,
		thinking: null,
		cost: null,
		reserved: 100_000,
		latency: null,
		attempt: 1,
		photos: null
	}
];

describe('domain/operator', () => {
	it('projects monthly budget gauges and filters audit calls', () => {
		const dec = callsInMonth(baseCalls, '2026-12-02T12:00:00Z');
		expect(dec.map((c) => c.id)).toEqual(['1']);
		expect(projectBudgetGauge(dec, 1_000_000)).toEqual({
			spent: 250_000,
			held: 0,
			remaining: 750_000,
			spentPct: 25,
			heldPct: 0
		});
		expect(
			filterAuditCalls(baseCalls, { user: '', persona: 'sam', reason: '', status: 'reserved' }).map(
				(c) => c.id
			)
		).toEqual(['2']);
		expect(summarizeCalls(dec)).toBe('1회 · 1,250 토큰 · $0.25');
	});

	it('emits semantic density tones and computes daily bar heights', () => {
		expect(densityMeta('routine_variation')).toEqual({ label: '평온', tone: 'neutral' });
		expect(densityMeta('goal_progress_or_hiccup')).toEqual({ label: '진전', tone: 'info' });
		expect(densityMeta('unexpected_event')).toEqual({ label: '해프닝', tone: 'warn' });
		expect(formatUsd(123_456, 4)).toBe('$0.1235');

		const days = computeDailyCounts(baseCalls, '2026-12-02T12:00:00Z');
		expect(days).toHaveLength(7);
		expect(days.at(-1)).toEqual({ day: '2026-12-02', count: 1, heightPct: 100 });
		expect(days[0].heightPct).toBe(4);
	});

	it('clamps 84-hour cycle progress percentage between 0 and 100', () => {
		const basePerson = {
			id: 'haruka',
			catchup: false,
			status: 'ok',
			headline: '',
			goal: null,
			next: '2026-12-04T06:00:00Z',
			retry: null,
			lease: null,
			pending: 0,
			completed: 0,
			episodes: []
		};
		expect(cyclePercent(basePerson, Date.parse('2026-12-02T12:00:00Z'))).toBe(50);
		expect(cyclePercent(basePerson, Date.parse('2026-12-10T12:00:00Z'))).toBe(100);
	});
});
