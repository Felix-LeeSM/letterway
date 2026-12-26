import { draftPreviewLine } from '#lib/domain/drafts.ts';
import {
	type Account,
	cityTimeLine,
	formatArrivalLabel,
	type InboxThread,
	type Penpal
} from '#lib/domain/mail.ts';
import { type ApiClient, apiClient } from '#lib/platform/apiClient.ts';
import {
	clearStoredDrafts,
	type DraftStorage,
	readAccountDrafts
} from '#lib/platform/draftStorage.ts';
import { passkey } from '#lib/platform/passkey.ts';

export type MailboxDeps = {
	client: ApiClient;
	passkey: (code: string) => Promise<Account>;
	nowIso: () => string;
	takeInvite: () => string;
	isFileProtocol: () => boolean;
	storage?: DraftStorage | null;
	notify: (message: string) => void;
};

export type InboxCardView = {
	thread: InboxThread;
	isUnread: boolean;
	hasDraft: boolean;
	isWaiting: boolean;
	isDelayed: boolean;
	cityTime: string;
	arrivalText: string;
	previewLang: 'ja' | 'en' | undefined;
};

export type DraftCardView = {
	person: Penpal;
	draftPreview: string;
	cityTime: string;
};

export function createMailboxState(deps: Partial<MailboxDeps> = {}) {
	const client = deps.client ?? apiClient;
	const resolved: MailboxDeps = {
		client,
		passkey: deps.passkey ?? ((code) => passkey(code, client.auth)),
		nowIso: deps.nowIso ?? (() => new Date().toISOString()),
		takeInvite:
			deps.takeInvite ??
			(() => (typeof window === 'undefined' ? '' : (window.takeInvite?.() ?? ''))),
		isFileProtocol:
			deps.isFileProtocol ??
			(() => typeof location !== 'undefined' && location.protocol === 'file:'),
		storage: deps.storage,
		notify: deps.notify ?? (() => undefined)
	};

	let account = $state<Account>();
	let authScreen = $state<'landing' | 'login'>('landing');
	let landingPreview = $state(false);
	let editingProfile = $state(false);
	let code = $state('');
	let recovery = $state(false);
	let ready = $state(false);
	let pending = $state(false);
	let error = $state('');
	let tab = $state('우편함');
	let current = $state<Penpal>();
	let selected = $state<Penpal>();
	let alertsOpen = $state(false);
	let unreadNotices = $state(0);
	let people = $state<Penpal[]>([]);
	let threads = $state<InboxThread[]>([]);
	let drafts = $state<Record<string, string>>({});
	let myInterests = $state<string[]>([]);
	let saving = $state(false);
	let clockIso = $state(resolved.nowIso());

	const activeChatIds = $derived(new Set(threads.map((t) => t.personaId)));
	const draftCards = $derived<DraftCardView[]>(
		people
			.filter((p) => !activeChatIds.has(p.id) && Boolean(drafts[p.id]))
			.map((person) => ({
				person,
				draftPreview: draftPreviewLine(drafts[person.id] ?? ''),
				cityTime: cityTimeLine(person.language, person.city, person.zone, clockIso)
			}))
	);
	const inboxCards = $derived<InboxCardView[]>(
		threads.map((thread) => ({
			thread,
			isUnread: thread.unread > 0,
			hasDraft: Boolean(drafts[thread.personaId]),
			isWaiting: thread.state === 'sending' || thread.state === 'scheduled',
			isDelayed: thread.state === 'delayed',
			cityTime: cityTimeLine(thread.language, thread.city, thread.zone, clockIso),
			arrivalText: formatArrivalLabel(thread),
			previewLang: thread.language === 'ja' ? 'ja' : thread.language === 'en' ? 'en' : undefined
		}))
	);
	const unreadThreads = $derived(threads.filter((t) => t.unread > 0).length);
	const personaNames = $derived(Object.fromEntries(people.map((p) => [p.id, p.name])));
	const isOperatorView = $derived(
		Boolean(
			account?.admin &&
				!current &&
				!selected &&
				!alertsOpen &&
				!landingPreview &&
				(tab === '운영 현황' || tab === '펜팔들의 하루')
		)
	);
	const showBottomNav = $derived(
		Boolean(
			account &&
				!current &&
				!selected &&
				!alertsOpen &&
				!landingPreview &&
				!isOperatorView &&
				!(tab === '내 프로필' && editingProfile)
		)
	);

	function refreshDrafts(): void {
		drafts = account ? readAccountDrafts(account.id, resolved.storage) : {};
	}

	async function loadAlertsCount(): Promise<void> {
		try {
			const res = await resolved.client.notifications.list();
			unreadNotices = res?.unread ?? 0;
		} catch {
			unreadNotices = 0;
		}
	}

	async function loadMyInterests(): Promise<void> {
		try {
			const res = await resolved.client.profile.get();
			myInterests = res?.interests ?? [];
		} catch {
			myInterests = [];
		}
	}

	async function load(): Promise<void> {
		try {
			const [list, mail] = await Promise.all([
				resolved.client.mail.listPeople(),
				resolved.client.mail.listInbox()
			]);
			clockIso = resolved.nowIso();
			people = list ?? [];
			threads = mail ?? [];
			refreshDrafts();
			void loadAlertsCount();
			void loadMyInterests();
		} catch {
			error = '우편함을 불러오지 못했어요. 잠시 후 다시 열어 주세요.';
		}
	}

	async function init(): Promise<void> {
		code = resolved.takeInvite();
		if (code) {
			authScreen = 'login';
		}
		try {
			if (resolved.isFileProtocol()) {
				return;
			}
			if (code) {
				const info = await resolved.client.auth.previewCode(code);
				recovery = info.recovery;
			} else {
				account = await resolved.client.auth.getSession();
				await load();
			}
		} catch {
			if (code) {
				code = '';
				error = '링크를 확인할 수 없어요. 새 초대를 요청해 주세요.';
			}
		} finally {
			ready = true;
		}
	}

	async function previewManualCode(trimmed: string): Promise<string> {
		pending = true;
		error = '';
		try {
			const info = await resolved.client.auth.previewCode(trimmed);
			code = trimmed;
			recovery = info.recovery;
			authScreen = 'login';
			return '';
		} catch {
			return '코드를 확인할 수 없어요. 새 링크를 요청해 주세요.';
		} finally {
			pending = false;
		}
	}

	async function login(): Promise<void> {
		pending = true;
		error = '';
		try {
			account = await resolved.passkey(code);
			code = '';
			recovery = false;
			tab = '우편함';
			await load();
			resolved.notify('우편함을 열었어요');
		} catch {
			error = '패스키를 확인하지 못했어요. 기기에서 다시 시도해 주세요.';
		} finally {
			pending = false;
		}
	}

	async function logout(): Promise<void> {
		try {
			await resolved.client.auth.logout();
			clearStoredDrafts(account?.id, resolved.storage);
			account = undefined;
			people = [];
			threads = [];
			drafts = {};
			myInterests = [];
			unreadNotices = 0;
			current = undefined;
			selected = undefined;
			alertsOpen = false;
			landingPreview = false;
			editingProfile = false;
			code = '';
			recovery = false;
			error = '';
			tab = '우편함';
			authScreen = 'login';
			resolved.notify('로그아웃했어요');
		} catch {
			error = '로그아웃을 완료하지 못했어요.';
		}
	}

	async function toggleFavourite(person: Penpal): Promise<void> {
		if (saving) {
			return;
		}
		saving = true;
		const desired = !person.favourite;
		try {
			await resolved.client.mail.setFavourite(person.id, desired);
			people = people.map((item) =>
				item.id === person.id ? { ...item, favourite: desired } : item
			);
			if (selected?.id === person.id) {
				selected = { ...selected, favourite: desired };
			}
			if (current?.id === person.id) {
				current = { ...current, favourite: desired };
			}
			resolved.notify(desired ? '즐겨찾기에 담았어요' : '즐겨찾기에서 뺐어요');
		} catch {
			resolved.notify('즐겨찾기를 변경하지 못했어요.');
		} finally {
			saving = false;
		}
	}

	function selectTab(next: string): void {
		current = undefined;
		selected = undefined;
		alertsOpen = false;
		landingPreview = false;
		editingProfile = false;
		tab = next;
		void load();
	}

	function openThreadById(personaId: string): void {
		const target = people.find((p) => p.id === personaId);
		if (!target) {
			resolved.notify('상대 정보를 불러오지 못했어요');
			return;
		}
		alertsOpen = false;
		current = target;
	}

	return {
		get account() {
			return account;
		},
		get authScreen() {
			return authScreen;
		},
		set authScreen(v: 'landing' | 'login') {
			authScreen = v;
		},
		get landingPreview() {
			return landingPreview;
		},
		set landingPreview(v: boolean) {
			landingPreview = v;
		},
		get editingProfile() {
			return editingProfile;
		},
		set editingProfile(v: boolean) {
			editingProfile = v;
		},
		get code() {
			return code;
		},
		set code(v: string) {
			code = v;
		},
		get recovery() {
			return recovery;
		},
		set recovery(v: boolean) {
			recovery = v;
		},
		get ready() {
			return ready;
		},
		get pending() {
			return pending;
		},
		get error() {
			return error;
		},
		set error(v: string) {
			error = v;
		},
		get tab() {
			return tab;
		},
		set tab(v: string) {
			tab = v;
		},
		get current() {
			return current;
		},
		set current(v: Penpal | undefined) {
			current = v;
		},
		get selected() {
			return selected;
		},
		set selected(v: Penpal | undefined) {
			selected = v;
		},
		get alertsOpen() {
			return alertsOpen;
		},
		set alertsOpen(v: boolean) {
			alertsOpen = v;
		},
		get unreadNotices() {
			return unreadNotices;
		},
		set unreadNotices(v: number) {
			unreadNotices = v;
		},
		get people() {
			return people;
		},
		get threads() {
			return threads;
		},
		get drafts() {
			return drafts;
		},
		get myInterests() {
			return myInterests;
		},
		get saving() {
			return saving;
		},
		get clockIso() {
			return clockIso;
		},
		get activeChatIds() {
			return activeChatIds;
		},
		get draftCards() {
			return draftCards;
		},
		get inboxCards() {
			return inboxCards;
		},
		get unreadThreads() {
			return unreadThreads;
		},
		get personaNames() {
			return personaNames;
		},
		get isOperatorView() {
			return isOperatorView;
		},
		get showBottomNav() {
			return showBottomNav;
		},
		init,
		load,
		loadAlertsCount,
		refreshDrafts,
		previewManualCode,
		login,
		logout,
		toggleFavourite,
		selectTab,
		openThreadById
	};
}
