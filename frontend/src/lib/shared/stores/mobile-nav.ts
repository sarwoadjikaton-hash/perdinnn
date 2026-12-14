import { writable } from 'svelte/store';

/**
 * @typedef {{ sheet: 'operasional' | 'administrasi'; groupId?: string | null; nonce: number } | null} MobileStackCommand
 */

/** @type {import('svelte/store').Writable<MobileStackCommand>} */
export const mobileStackCommand = writable(null);

/**
 * Open the mobile Stack Nav directly at a specific root sheet and optional pushed group.
 * @param {'operasional' | 'administrasi'} sheet
 * @param {string | null} [groupId]
 */
export function openMobileStack(sheet, groupId = null) {
	mobileStackCommand.set({
		sheet,
		groupId,
		nonce: Date.now()
	});
}
