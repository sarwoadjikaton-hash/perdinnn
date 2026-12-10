/// <reference types="@sveltejs/kit" />
import { build, files, version } from '$service-worker';

const CACHE = `siperdin-cache-${version}`;
const ASSETS = [...build, ...files];

self.addEventListener('install', (event) => {
	self.skipWaiting();

	async function addFilesToCache() {
		try {
			const cache = await caches.open(CACHE);
			await cache.addAll(ASSETS);
		} catch {
			// Ignore precache hiccups so SW installation never blocks
		}
	}

	event.waitUntil(addFilesToCache());
});

self.addEventListener('activate', (event) => {
	async function deleteOldCaches() {
		for (const key of await caches.keys()) {
			if (key !== CACHE) await caches.delete(key);
		}
	}

	event.waitUntil(Promise.all([deleteOldCaches(), self.clients.claim()]));
});

self.addEventListener('fetch', (event) => {
	if (event.request.method !== 'GET') return;

	const url = new URL(event.request.url);
	if (!url.protocol.startsWith('http')) return;
	if (url.origin !== self.location.origin) return;
	if (url.pathname.startsWith('/api')) return;

	// Only cache immutable build/static assets; let HTML navigations go straight to network
	if (!ASSETS.includes(url.pathname)) return;

	event.respondWith(
		caches.open(CACHE).then(async (cache) => {
			const cached = await cache.match(event.request);
			if (cached) return cached;
			const response = await fetch(event.request);
			if (response.status === 200) {
				cache.put(event.request, response.clone());
			}
			return response;
		})
	);
});

// Web Push Notifications (RFC 8291 / 8292 — Android, iOS 16.4+ PWA, Desktop)
self.addEventListener('push', (event) => {
	let data = {
		title: 'SIPERDIN Kemnaker RI',
		body: 'Ada pembaruan perjalanan dinas baru.',
		url: '/dashboard',
		tag: 'siperdin-notif'
	};

	if (event.data) {
		try {
			const parsed = event.data.json();
			data = { ...data, ...parsed };
		} catch {
			data.body = event.data.text() || data.body;
		}
	}

	event.waitUntil(
		self.registration.showNotification(data.title, {
			body: data.body,
			icon: '/icons/icon-192.png',
			badge: '/icons/icon-192.png',
			tag: data.tag || 'siperdin-notif',
			renotify: true,
			data: { url: data.url || '/dashboard' }
		})
	);
});

self.addEventListener('notificationclick', (event) => {
	event.notification.close();
	const targetUrl = event.notification?.data?.url || '/dashboard';

	event.waitUntil(
		self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((clientList) => {
			for (const client of clientList) {
				if ('focus' in client) {
					if ('navigate' in client) {
						client.navigate(targetUrl);
					}
					return client.focus();
				}
			}
			if (self.clients.openWindow) {
				return self.clients.openWindow(targetUrl);
			}
			return undefined;
		})
	);
});
