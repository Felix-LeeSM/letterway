import type { NoteEntry } from '#lib/domain/mail.ts';
import { type ApiClient, apiClient } from '#lib/platform/apiClient.ts';

export type NotesDeps = {
	client: ApiClient;
	notify: (message: string) => void;
};

export function createNotesState(deps: Partial<NotesDeps> = {}) {
	const resolved: NotesDeps = {
		client: deps.client ?? apiClient,
		notify: deps.notify ?? (() => undefined)
	};
	let saved = $state<NoteEntry[]>([]);
	let entry = $state<NoteEntry>();
	let busy = $state(false);
	let error = $state('');
	let version = 0;

	async function loadSaved(): Promise<void> {
		const req = ++version;
		try {
			const list = (await resolved.client.notes.listSaved()) ?? [];
			if (req === version) {
				saved = list;
			}
		} catch {
			if (req === version) {
				error = '노트를 불러오지 못했어요.';
			}
		}
	}

	async function loadTarget(noteId: string): Promise<void> {
		const req = ++version;
		error = '';
		entry = undefined;
		try {
			const loaded = await resolved.client.notes.getById(noteId);
			if (req === version) {
				entry = loaded;
			}
		} catch {
			if (req === version) {
				error = '노트를 불러오지 못했어요.';
			}
		}
	}

	async function toggle(note: NoteEntry, reloadList: boolean): Promise<void> {
		if (busy) {
			return;
		}
		busy = true;
		error = '';
		const nextSaved = !note.saved;
		try {
			await resolved.client.notes.setSaved(note.id, nextSaved);
			note.saved = nextSaved;
			resolved.notify(nextSaved ? '표현 노트에 저장했어요' : '표현 노트에서 뺐어요');
			if (reloadList) {
				await loadSaved();
			}
		} catch {
			error = '보관함을 변경하지 못했어요.';
		} finally {
			busy = false;
		}
	}

	async function removeSaved(note: NoteEntry): Promise<void> {
		if (busy) {
			return;
		}
		busy = true;
		error = '';
		try {
			await resolved.client.notes.setSaved(note.id, false);
			saved = saved.filter((item) => item.id !== note.id);
			resolved.notify('표현 노트에서 뺐어요');
		} catch {
			error = '보관함을 변경하지 못했어요.';
		} finally {
			busy = false;
		}
	}

	return {
		get saved() {
			return saved;
		},
		get entry() {
			return entry;
		},
		set entry(v: NoteEntry | undefined) {
			entry = v;
		},
		get busy() {
			return busy;
		},
		get error() {
			return error;
		},
		set error(v: string) {
			error = v;
		},
		loadSaved,
		loadTarget,
		toggle,
		removeSaved
	};
}
