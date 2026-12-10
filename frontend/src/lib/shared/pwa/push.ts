import { browser } from '$app/environment';
import { writable } from 'svelte/store';
import { api } from '$lib/shared/api';

/** @type {import('svelte/store').Writable<any>} */
export const deferredInstallPrompt = writable(null);

let swRegistrationPromise = null;

export function isIOSDevice() {
    if (!browser) return false;
    const ua = window.navigator.userAgent.toLowerCase();
    return /iphone|ipad|ipod/.test(ua);
}

export function isStandalonePWA() {
    if (!browser) return false;
    return (
        window.matchMedia('(display-mode: standalone)').matches ||
        (window.navigator as Navigator & { standalone?: boolean }).standalone === true
    );
}

export async function registerServiceWorker() {
    if (!browser || !('serviceWorker' in navigator)) return null;
    if (!swRegistrationPromise) {
        swRegistrationPromise = (async () => {
            try {
                // Clean up any legacy duplicate /sw.js registration if present
                const regs = await navigator.serviceWorker.getRegistrations();
                for (const reg of regs) {
                    const scriptURL = reg.active?.scriptURL || reg.waiting?.scriptURL || reg.installing?.scriptURL || '';
                    if (scriptURL.endsWith('/sw.js')) {
                        await reg.unregister();
                    }
                }
                // Wait for SvelteKit's native /service-worker.js registration (or register if not yet)
                const existing = await navigator.serviceWorker.getRegistration('/');
                if (existing) return existing;
                return await navigator.serviceWorker.ready;
            } catch (err) {
                console.warn('Service worker initialization failed:', err);
                swRegistrationPromise = null;
                return null;
            }
        })();
    }
    return swRegistrationPromise;
}

export function setupPWAInstallListener() {
    if (!browser) return () => {};
    const onBeforeInstallPrompt = (e) => {
        e.preventDefault();
        deferredInstallPrompt.set(e);
    };
    const onAppInstalled = () => {
        deferredInstallPrompt.set(null);
    };
    window.addEventListener('beforeinstallprompt', onBeforeInstallPrompt);
    window.addEventListener('appinstalled', onAppInstalled);
    return () => {
        window.removeEventListener('beforeinstallprompt', onBeforeInstallPrompt);
        window.removeEventListener('appinstalled', onAppInstalled);
    };
}

/** @param {string} base64String */
function urlBase64ToUint8Array(base64String) {
    const padding = '='.repeat((4 - (base64String.length % 4)) % 4);
    const base64 = (base64String + padding).replace(/-/g, '+').replace(/_/g, '/');
    const rawData = window.atob(base64);
    const outputArray = new Uint8Array(rawData.length);
    for (let i = 0; i < rawData.length; ++i) {
        outputArray[i] = rawData.charCodeAt(i);
    }
    return outputArray;
}

export async function getPushStatus() {
    if (!browser) {
        return {
            supported: false,
            iosNeedsInstall: false,
            isStandalone: false,
            permission: 'default',
            subscribed: false
        };
    }

    const ios = isIOSDevice();
    const standalone = isStandalonePWA();
    const hasPushAPI =
        'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;

    if (ios && !standalone) {
        return {
            supported: false,
            iosNeedsInstall: true,
            isStandalone: false,
            permission: 'default',
            subscribed: false
        };
    }

    if (!hasPushAPI) {
        return {
            supported: false,
            iosNeedsInstall: false,
            isStandalone: standalone,
            permission: 'denied',
            subscribed: false
        };
    }

    const reg = await registerServiceWorker();
    const sub = reg ? await reg.pushManager.getSubscription() : null;

    return {
        supported: true,
        iosNeedsInstall: false,
        isStandalone: standalone,
        permission: Notification.permission,
        subscribed: Boolean(sub)
    };
}

export async function enablePushNotifications() {
    if (!browser || !('Notification' in window) || !('serviceWorker' in navigator)) {
        throw new Error('Browser ini belum mendukung notifikasi push');
    }

    const permission = await Notification.requestPermission();
    if (permission !== 'granted') {
        throw new Error('Izin notifikasi tidak diberikan');
    }

    const reg = await registerServiceWorker();
    if (!reg) {
        throw new Error('Service Worker belum siap');
    }

    const { publicKey } = await api.getVapidPublicKey();
    if (!publicKey) {
        throw new Error('Kunci VAPID tidak tersedia');
    }

    let sub = await reg.pushManager.getSubscription();
    if (!sub) {
        sub = await reg.pushManager.subscribe({
            userVisibleOnly: true,
            applicationServerKey: urlBase64ToUint8Array(publicKey)
        });
    }

    const jsonSub = sub.toJSON();
    await api.subscribePush({
        endpoint: jsonSub.endpoint || '',
        keys: {
            p256dh: jsonSub.keys?.p256dh || '',
            auth: jsonSub.keys?.auth || ''
        }
    });

    return true;
}

export async function disablePushNotifications() {
    if (!browser || !('serviceWorker' in navigator)) return;
    const reg = await registerServiceWorker();
    const sub = reg ? await reg.pushManager.getSubscription() : null;
    const endpoint = sub?.endpoint || '';
    if (sub) {
        await sub.unsubscribe();
    }
    await api.unsubscribePush(endpoint);
}
