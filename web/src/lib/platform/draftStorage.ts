import {
	draftStorageKey,
	isAnyDraftKey,
	normalizeStoredDraft,
	parseAccountDraftKey,
	shouldPersistDraft
} from '#lib/domain/drafts.ts';

export interface DraftStorage {
	readonly length: number;
	key(index: number): string | null;
	getItem(key: string): string | null;
	setItem(key: string, value: string): void;
	removeItem(key: string): void;
}

function defaultStorage(): DraftStorage | null {
	try {
		return typeof window === 'undefined' ? null : window.localStorage;
	} catch {
		return null;
	}
}

function allKeys(storage: DraftStorage): string[] {
	const keys: string[] = [];
	for (let i = 0; i < storage.length; i++) {
		const k = storage.key(i);
		if (k) {
			keys.push(k);
		}
	}
	return keys;
}

export function readDraft(
	accountId: number,
	personaId: string,
	storage: DraftStorage | null = defaultStorage()
): string {
	const key = draftStorageKey(accountId, personaId);
	if (!key || !storage) {
		return '';
	}
	try {
		return normalizeStoredDraft(storage.getItem(key));
	} catch {
		return '';
	}
}

export function writeDraft(
	accountId: number,
	personaId: string,
	text: string,
	storage: DraftStorage | null = defaultStorage()
): boolean {
	const key = draftStorageKey(accountId, personaId);
	if (!key || !storage) {
		return false;
	}
	try {
		if (shouldPersistDraft(text)) {
			storage.setItem(key, text);
			return true;
		}
		storage.removeItem(key);
		return false;
	} catch {
		// 저장소 비활성·용량 초과 시 저장 실패를 반환해 허위 표시를 막는다
		return false;
	}
}

export function clearDraft(
	accountId: number,
	personaId: string,
	storage: DraftStorage | null = defaultStorage()
): void {
	const key = draftStorageKey(accountId, personaId);
	if (!key || !storage) {
		return;
	}
	try {
		storage.removeItem(key);
	} catch {
		// 저장소 접근 불가 환경은 무시한다
	}
}

export function readAccountDrafts(
	accountId: number,
	storage: DraftStorage | null = defaultStorage()
): Record<string, string> {
	const result: Record<string, string> = {};
	if (!storage || !Number.isInteger(accountId) || accountId <= 0) {
		return result;
	}
	try {
		for (const k of allKeys(storage)) {
			const personaId = parseAccountDraftKey(accountId, k);
			const value = personaId ? normalizeStoredDraft(storage.getItem(k)) : '';
			if (personaId && value) {
				result[personaId] = value;
			}
		}
		return result;
	} catch {
		return {};
	}
}

export function clearStoredDrafts(
	accountId?: number,
	storage: DraftStorage | null = defaultStorage()
): void {
	if (!storage) {
		return;
	}
	try {
		const scoped = accountId !== undefined && Number.isInteger(accountId) && accountId > 0;
		const targets = allKeys(storage).filter((k) =>
			scoped ? Boolean(parseAccountDraftKey(accountId, k)) : isAnyDraftKey(k)
		);
		for (const k of targets) {
			storage.removeItem(k);
		}
	} catch {
		// 저장소 접근 불가 환경은 무시한다
	}
}
