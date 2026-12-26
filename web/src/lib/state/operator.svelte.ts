import {
	type AdminCall,
	type AdminReport,
	type AuditFilters,
	callsInMonth,
	computeDailyCounts,
	filterAuditCalls,
	personaLanguage,
	projectBudgetGauge,
	stageOf,
	utcDayOffset
} from '#lib/domain/operator.ts';
import { dueAt } from '#lib/domain/timeline.ts';
import { describeWorldRuntime } from '#lib/domain/worldStatus.ts';
import { type ApiClient, api } from '#lib/platform/http.ts';

export type OperatorDeps = {
	api: ApiClient;
	notify: (message: string) => void;
};

export function createOperatorState(deps: Partial<OperatorDeps> = {}) {
	const resolved: OperatorDeps = {
		api: deps.api ?? api,
		notify: deps.notify ?? (() => undefined)
	};
	let report = $state<AdminReport>();
	let calls = $state<AdminCall[]>([]);
	let elapsed = $state(0);
	let busy = $state(false);
	let actionBusy = $state(false);
	let error = $state('');
	let filters = $state<AuditFilters>({ user: '', persona: '', reason: '', status: '' });
	let worldLanguage = $state('');
	let worldPhase = $state('');
	let selectedPersonaId = $state('');

	const now = $derived(report ? Date.parse(report.time) + elapsed : 0);
	const monthCalls = $derived(report ? callsInMonth(calls, report.time) : []);
	const filteredCalls = $derived(filterAuditCalls(calls, filters));
	const gauge = $derived(projectBudgetGauge(monthCalls, report?.limit ?? 0));
	const dailyCounts = $derived(report ? computeDailyCounts(calls, report.time) : []);
	const runtime = $derived(
		report
			? describeWorldRuntime({
					scheduler: report.scheduler,
					workerEnabled: report.workerEnabled ?? false,
					paused: report.paused,
					spent: gauge.spent,
					held: gauge.held,
					limit: report.limit,
					lastActive: report.lastActive,
					now
				})
			: undefined
	);
	const activePersonas = $derived(
		report ? report.people.filter((p) => p.status !== 'paused').length : 0
	);
	const filteredPeople = $derived.by(() => {
		const r = report;
		if (!r) {
			return [];
		}
		return r.people.filter(
			(person) =>
				(!worldLanguage || personaLanguage(person, r.languages) === worldLanguage) &&
				(!worldPhase || worldPhase === stageOf(person, now))
		);
	});
	const selectedPersona = $derived(
		filteredPeople.find((p) => p.id === selectedPersonaId) ?? filteredPeople[0] ?? report?.people[0]
	);
	const nextTickMs = $derived(
		report
			? Math.min(...report.people.filter((p) => p.status !== 'paused').map((p) => dueAt(p, now)))
			: Number.POSITIVE_INFINITY
	);
	const dayColumns = $derived.by(() => {
		const r = report;
		return r ? [0, 1, 2, 3, 4, 5, 6].map((n) => utcDayOffset(r.time, n)) : [];
	});
	const densityCounts = $derived.by(() => {
		const allEpisodes = report ? report.people.flatMap((p) => p.episodes ?? []) : [];
		return {
			calm: allEpisodes.filter((e) => e.kind === 'routine_variation').length,
			progress: allEpisodes.filter((e) => e.kind === 'goal_progress_or_hiccup').length,
			happening: allEpisodes.filter(
				(e) => e.kind !== 'routine_variation' && e.kind !== 'goal_progress_or_hiccup'
			).length
		};
	});

	async function reload(errorMessage = '관리 내역을 불러오지 못했어요.'): Promise<void> {
		busy = true;
		try {
			const [nextReport, nextCalls] = await Promise.all([
				resolved.api<AdminReport>('admin/world-status'),
				resolved.api<AdminCall[]>('admin/llm-calls')
			]);
			report = nextReport;
			calls = nextCalls ?? [];
			elapsed = 0;
			error = '';
			if (!selectedPersonaId && nextReport.people.length > 0) {
				selectedPersonaId = nextReport.people[0].id;
			}
		} catch {
			error = errorMessage;
		} finally {
			busy = false;
		}
	}

	async function runControl(
		path: string,
		body?: object,
		method = 'POST',
		successText?: string
	): Promise<{ code?: string; error?: string }> {
		if (actionBusy) {
			return {};
		}
		actionBusy = true;
		try {
			const result = await resolved.api<{ code?: string } | undefined>(
				`admin/${path}`,
				method,
				body
			);
			if (result?.code) {
				resolved.notify('일회용 링크를 발급했어요');
				return { code: result.code };
			}
			if (successText) {
				resolved.notify(successText);
			}
			await reload();
			return {};
		} catch {
			return { error: '처리하지 못했어요. 현재 설정과 작업 상태를 확인해 주세요.' };
		} finally {
			actionBusy = false;
		}
	}

	async function togglePersonaPause(personaId: string, currentlyPaused: boolean): Promise<void> {
		if (actionBusy) {
			return;
		}
		actionBusy = true;
		error = '';
		try {
			await resolved.api(`admin/world/${personaId}/pause`, 'PATCH', { paused: !currentlyPaused });
			resolved.notify(currentlyPaused ? '캐릭터 월드를 재개했어요' : '캐릭터 월드를 정지했어요');
			await reload('월드 관측 데이터를 불러오지 못했어요.');
		} catch {
			error = '상태를 변경하지 못했어요.';
		} finally {
			actionBusy = false;
		}
	}

	async function triggerManualTick(personaId: string): Promise<void> {
		if (actionBusy) {
			return;
		}
		actionBusy = true;
		error = '';
		try {
			await resolved.api(`admin/world/${personaId}/tick`, 'POST');
			resolved.notify('수동 1회 실행을 요청했어요');
			await reload('월드 관측 데이터를 불러오지 못했어요.');
		} catch {
			error = '수동 틱을 실행하지 못했어요. 호출 중지·예산·워커 상태를 확인해 주세요.';
		} finally {
			actionBusy = false;
		}
	}

	return {
		get report() {
			return report;
		},
		get calls() {
			return calls;
		},
		get elapsed() {
			return elapsed;
		},
		set elapsed(v: number) {
			elapsed = v;
		},
		get busy() {
			return busy;
		},
		get actionBusy() {
			return actionBusy;
		},
		get error() {
			return error;
		},
		set error(v: string) {
			error = v;
		},
		get filters() {
			return filters;
		},
		get worldLanguage() {
			return worldLanguage;
		},
		set worldLanguage(v: string) {
			worldLanguage = v;
		},
		get worldPhase() {
			return worldPhase;
		},
		set worldPhase(v: string) {
			worldPhase = v;
		},
		get selectedPersonaId() {
			return selectedPersonaId;
		},
		set selectedPersonaId(v: string) {
			selectedPersonaId = v;
		},
		get now() {
			return now;
		},
		get monthCalls() {
			return monthCalls;
		},
		get filteredCalls() {
			return filteredCalls;
		},
		get gauge() {
			return gauge;
		},
		get dailyCounts() {
			return dailyCounts;
		},
		get runtime() {
			return runtime;
		},
		get activePersonas() {
			return activePersonas;
		},
		get filteredPeople() {
			return filteredPeople;
		},
		get selectedPersona() {
			return selectedPersona;
		},
		get nextTickMs() {
			return nextTickMs;
		},
		get dayColumns() {
			return dayColumns;
		},
		get densityCounts() {
			return densityCounts;
		},
		reload,
		runControl,
		togglePersonaPause,
		triggerManualTick
	};
}
