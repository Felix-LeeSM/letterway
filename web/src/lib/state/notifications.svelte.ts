import { filterNotifications, type NoticeItem } from '#lib/domain/mail.ts';
import { type ApiClient, api } from '#lib/platform/http.ts';

export type NotificationsDeps = {
	api: ApiClient;
	notify: (message: string) => void;
};

export function createNotificationsState(deps: Partial<NotificationsDeps> = {}) {
	const resolved: NotificationsDeps = {
		api: deps.api ?? api,
		notify: deps.notify ?? (() => undefined)
	};
	let items = $state<NoticeItem[]>([]);
	let unreadCount = $state(0);
	let filter = $state<'all' | 'unread'>('all');
	let busy = $state(false);
	let loading = $state(true);
	let error = $state('');

	const visibleItems = $derived(filterNotifications(items, filter));

	async function load(onChange?: (unread: number) => void): Promise<void> {
		error = '';
		try {
			const res = await resolved.api<{ items: NoticeItem[]; unread: number }>('notifications');
			items = res.items ?? [];
			unreadCount = res.unread ?? 0;
			onChange?.(unreadCount);
		} catch {
			error = '알림을 불러오지 못했어요.';
		} finally {
			loading = false;
		}
	}

	async function markRead(item: NoticeItem, onChange?: (unread: number) => void): Promise<void> {
		if (busy || item.read) {
			return;
		}
		busy = true;
		try {
			await resolved.api(`notifications/${encodeURIComponent(item.id)}`, 'PUT');
			await load(onChange);
		} catch {
			error = '읽음 표시를 하지 못했어요.';
		} finally {
			busy = false;
		}
	}

	async function markAllRead(onChange?: (unread: number) => void): Promise<void> {
		if (busy || unreadCount === 0) {
			return;
		}
		busy = true;
		error = '';
		try {
			await resolved.api('notifications/read-all', 'PUT');
			await load(onChange);
			resolved.notify('모든 알림을 읽음으로 표시했어요');
		} catch {
			error = '모두 읽음 처리를 완료하지 못했어요.';
		} finally {
			busy = false;
		}
	}

	return {
		get items() {
			return items;
		},
		get unreadCount() {
			return unreadCount;
		},
		get filter() {
			return filter;
		},
		set filter(v: 'all' | 'unread') {
			filter = v;
		},
		get busy() {
			return busy;
		},
		get loading() {
			return loading;
		},
		get error() {
			return error;
		},
		get visibleItems() {
			return visibleItems;
		},
		load,
		markRead,
		markAllRead
	};
}
