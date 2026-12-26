import {
	formatPaceText,
	formatPartnerMeta,
	formatShortDateTime,
	formatTimeDiffFromSeoul,
	type ThreadDetail
} from '#lib/domain/mail.ts';
import {
	clearDraft,
	type DraftStorage,
	readDraft,
	writeDraft
} from '#lib/platform/draftStorage.ts';
import { type ApiClient, api } from '#lib/platform/http.ts';
import { downsize } from '#lib/platform/imageResize.ts';

export type ThreadDeps = {
	api: ApiClient;
	nowIso: () => string;
	resizeImage: (file: File) => Promise<Blob>;
	storage?: DraftStorage | null;
};

export function createThreadState(deps: Partial<ThreadDeps> = {}) {
	const resolved: ThreadDeps = {
		api: deps.api ?? api,
		nowIso: deps.nowIso ?? (() => new Date().toISOString()),
		resizeImage: deps.resizeImage ?? downsize,
		storage: deps.storage
	};
	let thread = $state<ThreadDetail>();
	let error = $state('');
	let hasDraft = $state(false);
	let clockIso = $state(resolved.nowIso());
	let version = 0;

	const isWaiting = $derived(thread?.state === 'scheduled' || thread?.state === 'sending');

	function syncDraft(accountId: number, personaId: string): boolean {
		hasDraft = Boolean(readDraft(accountId, personaId, resolved.storage));
		return hasDraft;
	}

	function loadDraft(accountId: number, personaId: string): string {
		const saved = readDraft(accountId, personaId, resolved.storage);
		hasDraft = Boolean(saved);
		return saved;
	}

	function saveDraft(accountId: number, personaId: string, text: string): boolean {
		const saved = writeDraft(accountId, personaId, text, resolved.storage);
		hasDraft = saved;
		return saved;
	}

	function removeDraft(accountId: number, personaId: string): void {
		clearDraft(accountId, personaId, resolved.storage);
		hasDraft = false;
	}

	function metaLine(city: string, distance: number, zone: string): string {
		return formatPartnerMeta(city, distance, zone, clockIso);
	}

	function paceText(pace: string): string {
		return formatPaceText(pace);
	}

	function partnerLocalLabel(dateIso: string, zone: string, city: string): string {
		const formatted = formatShortDateTime(dateIso, zone);
		const diff = formatTimeDiffFromSeoul(zone, dateIso);
		const prefix = city ? `${city} 현지 ` : '현지 ';
		return `${prefix}${formatted}${diff ? ` (${diff})` : ''}`;
	}

	async function load(personaId: string): Promise<boolean> {
		const request = ++version;
		try {
			const result = await resolved.api<ThreadDetail>(`threads/${personaId}`);
			if (request !== version) {
				return false;
			}
			clockIso = resolved.nowIso();
			result.letters ??= [];
			thread = result;
			error = '';
			const last = result.letters.at(-1);
			if (last && result.letters.some((letter) => letter.from === 'persona' && !letter.read)) {
				await resolved.api(`threads/${personaId}/read/${last.id}`, 'PUT');
			}
			return true;
		} catch {
			if (request !== version) {
				return false;
			}
			error = '편지를 불러오지 못했어요. 잠시 뒤 다시 열어 주세요.';
			return false;
		}
	}

	async function sendLetter(
		accountId: number,
		personaId: string,
		text: string,
		blobs: Blob[]
	): Promise<{ ok: boolean; error: string }> {
		const body = new FormData();
		body.set('text', new Blob([text], { type: 'text/plain' }), 'letter.txt');
		for (const blob of blobs) {
			body.append('photos', blob, 'attachment.jpg');
		}
		try {
			await resolved.api(`threads/${personaId}`, 'POST', body);
			removeDraft(accountId, personaId);
			return { ok: true, error: '' };
		} catch {
			return {
				ok: false,
				error: '전송을 확인하지 못했어요. 우편함을 확인한 뒤 다시 시도해 주세요.'
			};
		}
	}

	function cancelPending(): void {
		version++;
	}

	return {
		get thread() {
			return thread;
		},
		get error() {
			return error;
		},
		set error(v: string) {
			error = v;
		},
		get hasDraft() {
			return hasDraft;
		},
		set hasDraft(v: boolean) {
			hasDraft = v;
		},
		get isWaiting() {
			return isWaiting;
		},
		resizeImage: resolved.resizeImage,
		syncDraft,
		loadDraft,
		saveDraft,
		removeDraft,
		metaLine,
		paceText,
		partnerLocalLabel,
		load,
		sendLetter,
		cancelPending
	};
}
