import { describe, expect, it } from 'vitest';
import {
	draftPreviewLine,
	draftStorageKey,
	isAnyDraftKey,
	normalizeStoredDraft,
	parseAccountDraftKey,
	shouldPersistDraft
} from '#lib/domain/drafts.ts';
import {
	clearDraft,
	clearStoredDrafts,
	type DraftStorage,
	readAccountDrafts,
	readDraft,
	writeDraft
} from './draftStorage.ts';

function fakeStorage(initial: Record<string, string> = {}): DraftStorage {
	const map = new Map<string, string>(Object.entries(initial));
	return {
		get length() {
			return map.size;
		},
		key: (index) => Array.from(map.keys())[index] ?? null,
		getItem: (key) => map.get(key) ?? null,
		setItem: (key, value) => {
			map.set(key, value);
		},
		removeItem: (key) => {
			map.delete(key);
		}
	};
}

function throwingStorage(): DraftStorage {
	const fail = () => {
		throw new Error('blocked');
	};
	return {
		get length() {
			return 0;
		},
		key: fail,
		getItem: fail,
		setItem: fail,
		removeItem: fail
	};
}

describe('편지 초안 순수 규칙 및 저장소 어댑터', () => {
	it('계정과 상대 ID로 격리된 저장 키를 만들고 파싱한다', () => {
		expect(draftStorageKey(1, 'haruka')).toBe('heyagent:draft:1:haruka');
		expect(draftStorageKey(0, 'haruka')).toBe('');
		expect(draftStorageKey(1.5, 'haruka')).toBe('');
		expect(parseAccountDraftKey(1, 'heyagent:draft:1:haruka')).toBe('haruka');
		expect(parseAccountDraftKey(1, 'heyagent:draft:10:haruka')).toBeNull();
		expect(isAnyDraftKey('heyagent:draft:1:haruka')).toBe(true);
		expect(isAnyDraftKey('other:key')).toBe(false);
		expect(shouldPersistDraft('  \n ')).toBe(false);
		expect(normalizeStoredDraft('첫 줄\n둘째 줄')).toBe('첫 줄\n둘째 줄');
		expect(draftPreviewLine('첫 줄\n  둘째   줄 ')).toBe('첫 줄 둘째 줄');
	});

	it('계정·상대별 저장·복원·격리와 저장 성공 여부를 반환한다', () => {
		const store = fakeStorage();
		expect(writeDraft(1, 'haruka', '첫 줄\n둘째 줄', store)).toBe(true);
		expect(writeDraft(2, 'haruka', '다른 계정 글', store)).toBe(true);
		expect(readDraft(1, 'haruka', store)).toBe('첫 줄\n둘째 줄');
		expect(readDraft(2, 'haruka', store)).toBe('다른 계정 글');
		expect(readAccountDrafts(1, store)).toEqual({ haruka: '첫 줄\n둘째 줄' });
		expect(writeDraft(1, 'haruka', '   \n ', store)).toBe(false);
		expect(readAccountDrafts(1, store)).toEqual({});
		expect(writeDraft(1, 'ren', '다시 저장', store)).toBe(true);
		clearDraft(1, 'ren', store);
		expect(readDraft(1, 'ren', store)).toBe('');
	});

	it('로그아웃 정리 시 초안만 제거하고 저장소 예외 시 false를 반환한다', () => {
		const store = fakeStorage({ 'theme:tone': 'T1' });
		expect(writeDraft(1, 'haruka', '계정1', store)).toBe(true);
		expect(writeDraft(2, 'haruka', '계정2', store)).toBe(true);
		clearStoredDrafts(1, store);
		expect(readAccountDrafts(1, store)).toEqual({});
		expect(readAccountDrafts(2, store)).toEqual({ haruka: '계정2' });
		expect(store.getItem('theme:tone')).toBe('T1');
		clearStoredDrafts(undefined, store);
		expect(readAccountDrafts(2, store)).toEqual({});
		const broken = throwingStorage();
		expect(writeDraft(1, 'haruka', '글', broken)).toBe(false);
		expect(readDraft(1, 'haruka', broken)).toBe('');
		expect(readAccountDrafts(1, broken)).toEqual({});
		expect(() => clearStoredDrafts(1, broken)).not.toThrow();
	});
});
