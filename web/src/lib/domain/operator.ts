import type { BadgeTone } from './mail.ts';
import { dueAt } from './timeline.ts';
import type { WorldRuntimeStatus } from './worldStatus.ts';

export type AdminCall = {
	id: string;
	time: string;
	catchup: boolean;
	letters: number;
	purpose: string;
	reason: string;
	status: string;
	persona: string;
	user: string | null;
	name: string | null;
	handle: string | null;
	model: string;
	ref: number;
	error: string | null;
	input: number | null;
	output: number | null;
	thinking: number | null;
	cost: number | null;
	reserved: number;
	latency: number | null;
	attempt: number;
	photos: number | null;
};

export type WorldAnchors = {
	meal: string;
	commute: string;
	detail: string;
};

export type WorldEpisode = {
	date: string;
	kind: string;
	text: string;
};

export type WorldEvent = {
	date: string;
	workId: string;
	kind: string;
};

export type WorldPerson = {
	id: string;
	name?: string;
	city?: string;
	country?: string;
	language?: string;
	job?: string;
	zone?: string;
	date?: string;
	catchup: boolean;
	status: string;
	headline: string;
	goal: string | null;
	next: string;
	retry: string | null;
	lease: string | null;
	error?: string | null;
	pending: number;
	completed: number;
	anchors?: WorldAnchors;
	episodes: WorldEpisode[];
	events?: WorldEvent[];
};

export type QueueJob = {
	id: string;
	persona: string;
	user: string;
	status: string;
	error: string | null;
	due: string;
	next: string;
	attempt: number;
};

export type AdminReport = {
	languages: Record<string, string>;
	workerEnabled?: boolean;
	time: string;
	limit: number;
	paused: boolean;
	models: string[];
	scheduler: string;
	lastActive: string | null;
	people: WorldPerson[];
	users: { id: string; name: string | null; handle: string | null }[];
	queue: QueueJob[];
};

export type AuditFilters = {
	user: string;
	persona: string;
	reason: string;
	status: string;
};

export type BudgetGauge = {
	spent: number;
	held: number;
	remaining: number;
	spentPct: number;
	heldPct: number;
};

export function stageOf(p: WorldPerson, at: number): string {
	if (p.status === 'paused') {
		return '정지';
	}
	if (p.lease && Date.parse(p.lease) > at) {
		return '실행 중';
	}
	if (p.status === 'retrying') {
		return '재시도';
	}
	if (p.status === 'error') {
		return '오류';
	}
	return dueAt(p, at) <= at ? '대기' : '예정';
}

export function densityMeta(kind: string): { label: string; tone: BadgeTone } {
	if (kind === 'routine_variation') {
		return { label: '평온', tone: 'neutral' };
	}
	if (kind === 'goal_progress_or_hiccup') {
		return { label: '진전', tone: 'info' };
	}
	return { label: '해프닝', tone: 'warn' };
}

export function runtimeToneToBadge(tone: WorldRuntimeStatus['tone']): BadgeTone {
	if (tone === 'ok') {
		return 'ok';
	}
	if (tone === 'err') {
		return 'danger';
	}
	if (tone === 'warn') {
		return 'warn';
	}
	return 'info';
}

export function slotBadgeTone(label: string): BadgeTone {
	if (label.includes('완료')) {
		return 'ok';
	}
	if (label === '오류') {
		return 'danger';
	}
	if (label === '재시도') {
		return 'warn';
	}
	return 'accent';
}

export function formatUsd(micro: number, maxDigits = 6): string {
	return new Intl.NumberFormat('en-US', {
		style: 'currency',
		currency: 'USD',
		maximumFractionDigits: maxDigits
	}).format(micro / 1_000_000);
}

export function formatDateTime(iso: string): string {
	const parsed = new Date(iso);
	return Number.isNaN(parsed.getTime()) ? '' : parsed.toLocaleString('ko-KR');
}

export function utcDayOffset(baseIso: string, offsetDays: number): string {
	return new Date(Date.parse(baseIso) + 86_400_000 * offsetDays).toISOString().slice(0, 10);
}

export function personaLanguage(person: WorldPerson, languages: Record<string, string>): string {
	return person.language || languages[person.id] || '';
}

export function personaLabel(person: WorldPerson): string {
	return person.name || person.id;
}

export function cyclePercent(person: WorldPerson, now: number): number {
	const remainingHours = (Date.parse(person.next) - now) / 3_600_000;
	return Math.round(Math.min(100, Math.max(0, ((84 - remainingHours) / 84) * 100)));
}

export function callsInMonth(calls: AdminCall[], refIso: string): AdminCall[] {
	const monthPrefix = new Date(refIso).toISOString().slice(0, 7);
	return calls.filter((c) => new Date(c.time).toISOString().slice(0, 7) === monthPrefix);
}

export function filterAuditCalls(calls: AdminCall[], filters: AuditFilters): AdminCall[] {
	return calls.filter(
		(c) =>
			(!filters.user || filters.user === c.user) &&
			(!filters.persona || filters.persona === c.persona) &&
			(!filters.reason || filters.reason === c.reason) &&
			(!filters.status || filters.status === c.status)
	);
}

export function projectBudgetGauge(monthCalls: AdminCall[], limit: number): BudgetGauge {
	const spent = monthCalls.reduce((n, c) => n + (c.cost ?? 0), 0);
	const held = monthCalls.reduce(
		(n, c) => n + (c.status === 'reserved' || c.status === 'failed' ? c.reserved : 0),
		0
	);
	const remaining = Math.max(0, limit - spent - held);
	const spentPct = limit > 0 ? Math.min(100, Math.round((spent / limit) * 100)) : 0;
	const heldPct =
		limit > 0 && held > 0
			? Math.min(100 - spentPct, Math.max(1, Math.round((held / limit) * 100)))
			: 0;
	return { spent, held, remaining, spentPct, heldPct };
}

export function summarizeCalls(list: AdminCall[]): string {
	const cost = list.reduce((n, c) => n + (c.cost ?? 0), 0);
	const tokens = list.reduce((n, c) => n + (c.input ?? 0) + (c.output ?? 0) + (c.thinking ?? 0), 0);
	return `${list.length}회 · ${tokens.toLocaleString('en-US')} 토큰 · ${formatUsd(cost)}`;
}

export function computeDailyCounts(
	calls: AdminCall[],
	baseIso: string
): { day: string; count: number; heightPct: number }[] {
	const rows = [6, 5, 4, 3, 2, 1, 0].map((offset) => {
		const day = utcDayOffset(baseIso, -offset);
		return {
			day,
			count: calls.filter((c) => new Date(c.time).toISOString().slice(0, 10) === day).length
		};
	});
	const maxDaily = Math.max(1, ...rows.map((d) => d.count));
	return rows.map((row) => ({
		...row,
		heightPct: row.count > 0 ? Math.max(10, Math.round((row.count / maxDaily) * 100)) : 4
	}));
}
