<script lang="ts">
	import { onMount } from 'svelte';
	import {
		Bold,
		Italic,
		Underline,
		Strikethrough,
		AlignLeft,
		AlignCenter,
		AlignRight,
		AlignJustify,
		List,
		ListOrdered,
		IndentIncrease,
		IndentDecrease,
		Undo2,
		Redo2,
		RemoveFormatting
	} from 'lucide-svelte';
	import { plainTextToInitialHtml, sanitizeWordHtml, extractPlainText } from './utils';

	export let value: string = '';
	export let placeholder: string = 'Tulis isi laporan perjalanan dinas di sini...';
	export let disabled: boolean = false;

	const FONT_FAMILIES = [
		'Arial',
		'Times New Roman',
		'Calibri',
		'Georgia',
		'Verdana',
		'Tahoma',
		'Courier New'
	];

	const FONT_SIZES_PT = ['8', '9', '10', '10.5', '11', '12', '14', '16', '18', '20', '24'];

	let editorEl: HTMLDivElement | null = null;
	let lastSyncedValue = '';
	let isEmpty = true;
	let savedRange: Range | null = null;

	let activeBold = false;
	let activeItalic = false;
	let activeUnderline = false;
	let activeStrike = false;
	let activeListUl = false;
	let activeListOl = false;
	let activeAlign: 'left' | 'center' | 'right' | 'justify' = 'justify';
	let activeBlock: 'p' | 'h3' = 'p';
	let activeFontFamily: string = 'Arial';
	let activeFontSizePt: string = '10.5';

	function syncFromExternalValue(nextVal: string) {
		if (!editorEl) return;
		if (nextVal === lastSyncedValue) return;
		const html = plainTextToInitialHtml(nextVal || '');
		if (editorEl.innerHTML !== html) {
			editorEl.innerHTML = html;
		}
		lastSyncedValue = nextVal || '';
		isEmpty = extractPlainText(html).length === 0;
	}

	$: if (editorEl && value !== lastSyncedValue) {
		syncFromExternalValue(value);
	}

	onMount(() => {
		try {
			document.execCommand('defaultParagraphSeparator', false, 'p');
			document.execCommand('styleWithCSS', false, 'true');
		} catch {
			// Ignore if unsupported
		}
		syncFromExternalValue(value);

		const onSelectionChange = () => {
			if (!editorEl) return;
			const sel = window.getSelection();
			if (sel && sel.rangeCount > 0 && sel.anchorNode && editorEl.contains(sel.anchorNode)) {
				savedRange = sel.getRangeAt(0).cloneRange();
				refreshToolbarState();
			}
		};
		document.addEventListener('selectionchange', onSelectionChange);
		return () => {
			document.removeEventListener('selectionchange', onSelectionChange);
		};
	});

	function restoreSelection() {
		if (!editorEl) return;
		editorEl.focus();
		if (savedRange) {
			const sel = window.getSelection();
			if (sel) {
				sel.removeAllRanges();
				sel.addRange(savedRange);
			}
		}
	}

	function emitValue() {
		if (!editorEl) return;
		const plain = extractPlainText(editorEl.innerHTML);
		isEmpty = plain.length === 0;
		const nextHtml = isEmpty ? '' : editorEl.innerHTML;
		lastSyncedValue = nextHtml;
		value = nextHtml;
	}

	function normalizeDetectedFont(raw: string): string {
		const first = (raw || '').split(',')[0].replace(/['"]/g, '').trim();
		const match = FONT_FAMILIES.find((f) => f.toLowerCase() === first.toLowerCase());
		return match || 'Arial';
	}

	function nearestFontSizePt(pxVal: number): string {
		const pt = pxVal * 0.75; // 1pt = 1.333px
		let closest = '10.5';
		let bestDiff = Infinity;
		for (const candidate of FONT_SIZES_PT) {
			const diff = Math.abs(parseFloat(candidate) - pt);
			if (diff < bestDiff) {
				bestDiff = diff;
				closest = candidate;
			}
		}
		return closest;
	}

	function refreshToolbarState() {
		if (typeof document === 'undefined' || !editorEl) return;
		try {
			activeBold = document.queryCommandState('bold');
			activeItalic = document.queryCommandState('italic');
			activeUnderline = document.queryCommandState('underline');
			activeStrike = document.queryCommandState('strikeThrough');
			activeListUl = document.queryCommandState('insertUnorderedList');
			activeListOl = document.queryCommandState('insertOrderedList');

			if (document.queryCommandState('justifyCenter')) {
				activeAlign = 'center';
			} else if (document.queryCommandState('justifyRight')) {
				activeAlign = 'right';
			} else if (document.queryCommandState('justifyLeft')) {
				activeAlign = 'left';
			} else {
				activeAlign = 'justify';
			}

			const blockVal = (document.queryCommandValue('formatBlock') || '').toLowerCase();
			activeBlock = blockVal.includes('h3') ? 'h3' : 'p';

			const sel = window.getSelection();
			if (sel && sel.anchorNode && editorEl.contains(sel.anchorNode)) {
				const el =
					sel.anchorNode.nodeType === Node.ELEMENT_NODE
						? (sel.anchorNode as HTMLElement)
						: sel.anchorNode.parentElement;
				if (el) {
					const cs = window.getComputedStyle(el);
					activeFontFamily = normalizeDetectedFont(cs.fontFamily);
					const px = parseFloat(cs.fontSize || '14');
					if (!Number.isNaN(px) && px > 0) {
						activeFontSizePt = nearestFontSizePt(px);
					}
				}
			}
		} catch {
			// Ignore queryCommandState errors on detached selections
		}
	}

	function runCmd(cmd: string, arg?: string) {
		if (disabled || !editorEl) return;
		restoreSelection();
		try {
			document.execCommand(cmd, false, arg);
		} catch {
			// Ignore unsupported command
		}
		emitValue();
		refreshToolbarState();
	}

	function handleBlockChange(e: Event) {
		const target = e.currentTarget as HTMLSelectElement;
		const val = target.value === 'h3' ? '<h3>' : '<p>';
		runCmd('formatBlock', val);
	}

	function handleFontFamilyChange(e: Event) {
		const target = e.currentTarget as HTMLSelectElement;
		const family = target.value;
		activeFontFamily = family;
		if (disabled || !editorEl) return;
		restoreSelection();
		try {
			document.execCommand('styleWithCSS', false, 'true');
			document.execCommand('fontName', false, family);
		} catch {
			// Ignore
		}
		emitValue();
		refreshToolbarState();
	}

	function handleFontSizeChange(e: Event) {
		const target = e.currentTarget as HTMLSelectElement;
		const pt = target.value;
		activeFontSizePt = pt;
		if (disabled || !editorEl) return;
		restoreSelection();

		const sel = window.getSelection();
		if (sel && sel.rangeCount > 0 && !sel.isCollapsed) {
			try {
				// Use fontSize=7 marker then replace with exact CSS pt span
				document.execCommand('styleWithCSS', false, 'false');
				document.execCommand('fontSize', false, '7');
				const markers = editorEl.querySelectorAll('font[size="7"]');
				markers.forEach((fontEl) => {
					const span = document.createElement('span');
					span.style.fontSize = `${pt}pt`;
					while (fontEl.firstChild) {
						span.appendChild(fontEl.firstChild);
					}
					fontEl.parentNode?.replaceChild(span, fontEl);
				});
				document.execCommand('styleWithCSS', false, 'true');
			} catch {
				// Fallback
			}
		} else {
			// Collapsed caret: insert styled zero-width-space span so next typed chars use chosen pt
			const span = document.createElement('span');
			span.style.fontSize = `${pt}pt`;
			span.appendChild(document.createTextNode('\u200B'));
			if (sel && sel.rangeCount > 0) {
				const range = sel.getRangeAt(0);
				range.insertNode(span);
				const nextRange = document.createRange();
				nextRange.setStart(span.firstChild as Text, 1);
				nextRange.collapse(true);
				sel.removeAllRanges();
				sel.addRange(nextRange);
				savedRange = nextRange.cloneRange();
			}
		}
		emitValue();
		refreshToolbarState();
	}

	function handlePaste(e: ClipboardEvent) {
		if (disabled || !editorEl) return;
		e.preventDefault();
		const htmlData = e.clipboardData?.getData('text/html');
		const textData = e.clipboardData?.getData('text/plain') || '';
		if (htmlData && htmlData.trim()) {
			const clean = sanitizeWordHtml(htmlData);
			document.execCommand('insertHTML', false, clean);
		} else if (textData) {
			const html = plainTextToInitialHtml(textData);
			document.execCommand('insertHTML', false, html);
		}
		emitValue();
		refreshToolbarState();
	}

	function handleKeyDown(e: KeyboardEvent) {
		if (disabled) return;
		if (e.key === 'Tab') {
			e.preventDefault();
			runCmd(e.shiftKey ? 'outdent' : 'indent');
		}
	}

	function btnClass(active: boolean): string {
		return active
			? 'p-1.5 rounded-md bg-[#14378c] text-white transition-colors cursor-pointer'
			: 'p-1.5 rounded-md text-slate-600 hover:bg-slate-200/70 hover:text-slate-900 transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed';
	}
</script>

<div
	class="rounded-xl border border-slate-200 bg-white shadow-xs overflow-hidden {disabled
		? 'opacity-80'
		: 'focus-within:border-[#14378c]/50 focus-within:ring-2 focus-within:ring-[#14378c]/10'} transition-colors"
>
	<!-- Word-style Ribbon Toolbar -->
	<div
		class="flex flex-wrap items-center gap-1 px-2.5 py-2 bg-slate-50 border-b border-slate-200 select-none"
		role="toolbar"
		aria-label="Toolbar Editor Laporan"
	>
		<!-- History -->
		<div class="flex items-center gap-0.5 pr-2 border-r border-slate-200">
			<button
				type="button"
				title="Urungkan (Ctrl+Z)"
				aria-label="Urungkan"
				class={btnClass(false)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('undo')}
			>
				<Undo2 class="w-4 h-4" />
			</button>
			<button
				type="button"
				title="Ulangi (Ctrl+Y)"
				aria-label="Ulangi"
				class={btnClass(false)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('redo')}
			>
				<Redo2 class="w-4 h-4" />
			</button>
		</div>

		<!-- Block Style, Font Family & Font Size -->
		<div class="flex flex-wrap items-center gap-1.5 px-1.5 border-r border-slate-200">
			<select
				aria-label="Gaya Paragraf"
				title="Gaya Paragraf"
				value={activeBlock}
				{disabled}
				on:change={handleBlockChange}
				class="h-7 rounded-md border border-slate-200 bg-white px-2 text-xs font-medium text-slate-700 focus:border-[#14378c] focus:outline-none cursor-pointer disabled:opacity-50"
			>
				<option value="p">Paragraf</option>
				<option value="h3">Subjudul</option>
			</select>

			<select
				aria-label="Jenis Font"
				title="Jenis Font"
				value={activeFontFamily}
				{disabled}
				on:change={handleFontFamilyChange}
				class="h-7 min-w-[132px] rounded-md border border-slate-200 bg-white px-2 text-xs font-medium text-slate-700 focus:border-[#14378c] focus:outline-none cursor-pointer disabled:opacity-50"
			>
				{#each FONT_FAMILIES as font}
					<option value={font} style="font-family: '{font}', sans-serif;">{font}</option>
				{/each}
			</select>

			<select
				aria-label="Ukuran Font"
				title="Ukuran Font (pt)"
				value={activeFontSizePt}
				{disabled}
				on:change={handleFontSizeChange}
				class="h-7 w-[68px] rounded-md border border-slate-200 bg-white px-2 text-xs font-medium text-slate-700 tabular-nums focus:border-[#14378c] focus:outline-none cursor-pointer disabled:opacity-50"
			>
				{#each FONT_SIZES_PT as pt}
					<option value={pt}>{pt}</option>
				{/each}
			</select>
		</div>

		<!-- Text Formatting -->
		<div class="flex items-center gap-0.5 px-1.5 border-r border-slate-200">
			<button
				type="button"
				title="Tebal (Ctrl+B)"
				aria-label="Tebal"
				class={btnClass(activeBold)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('bold')}
			>
				<Bold class="w-4 h-4" />
			</button>
			<button
				type="button"
				title="Miring (Ctrl+I)"
				aria-label="Miring"
				class={btnClass(activeItalic)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('italic')}
			>
				<Italic class="w-4 h-4" />
			</button>
			<button
				type="button"
				title="Garis Bawah (Ctrl+U)"
				aria-label="Garis Bawah"
				class={btnClass(activeUnderline)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('underline')}
			>
				<Underline class="w-4 h-4" />
			</button>
			<button
				type="button"
				title="Coret"
				aria-label="Coret"
				class={btnClass(activeStrike)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('strikeThrough')}
			>
				<Strikethrough class="w-4 h-4" />
			</button>
		</div>

		<!-- Alignment -->
		<div class="flex items-center gap-0.5 px-1.5 border-r border-slate-200">
			<button
				type="button"
				title="Rata Kiri"
				aria-label="Rata Kiri"
				class={btnClass(activeAlign === 'left')}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('justifyLeft')}
			>
				<AlignLeft class="w-4 h-4" />
			</button>
			<button
				type="button"
				title="Rata Tengah"
				aria-label="Rata Tengah"
				class={btnClass(activeAlign === 'center')}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('justifyCenter')}
			>
				<AlignCenter class="w-4 h-4" />
			</button>
			<button
				type="button"
				title="Rata Kanan"
				aria-label="Rata Kanan"
				class={btnClass(activeAlign === 'right')}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('justifyRight')}
			>
				<AlignRight class="w-4 h-4" />
			</button>
			<button
				type="button"
				title="Rata Kiri-Kanan (Justify)"
				aria-label="Rata Kiri-Kanan"
				class={btnClass(activeAlign === 'justify')}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('justifyFull')}
			>
				<AlignJustify class="w-4 h-4" />
			</button>
		</div>

		<!-- Lists & Indent -->
		<div class="flex items-center gap-0.5 px-1.5 border-r border-slate-200">
			<button
				type="button"
				title="Daftar Poin"
				aria-label="Daftar Poin"
				class={btnClass(activeListUl)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('insertUnorderedList')}
			>
				<List class="w-4 h-4" />
			</button>
			<button
				type="button"
				title="Daftar Nomor"
				aria-label="Daftar Nomor"
				class={btnClass(activeListOl)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('insertOrderedList')}
			>
				<ListOrdered class="w-4 h-4" />
			</button>
			<button
				type="button"
				title="Kurangi Indentasi (Shift+Tab)"
				aria-label="Kurangi Indentasi"
				class={btnClass(false)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('outdent')}
			>
				<IndentDecrease class="w-4 h-4" />
			</button>
			<button
				type="button"
				title="Tambah Indentasi (Tab)"
				aria-label="Tambah Indentasi"
				class={btnClass(false)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('indent')}
			>
				<IndentIncrease class="w-4 h-4" />
			</button>
		</div>

		<!-- Clear Formatting -->
		<div class="flex items-center gap-0.5 pl-1">
			<button
				type="button"
				title="Bersihkan Format"
				aria-label="Bersihkan Format"
				class={btnClass(false)}
				{disabled}
				on:mousedown|preventDefault={() => runCmd('removeFormat')}
			>
				<RemoveFormatting class="w-4 h-4" />
			</button>
		</div>
	</div>

	<!-- A4 Paper-Style Editing Workspace -->
	<div class="bg-slate-100/80 p-3 sm:p-5">
		<div
			class="relative mx-auto max-w-[780px] min-h-[340px] rounded-sm border border-slate-200 bg-white px-5 py-6 sm:px-10 sm:py-8 shadow-xs"
		>
			{#if isEmpty}
				<div
					class="pointer-events-none absolute top-6 left-5 right-5 sm:top-8 sm:left-10 sm:right-10 text-sm text-slate-400 leading-relaxed"
					style="font-family: Arial, Helvetica, sans-serif;"
				>
					{placeholder}
				</div>
			{/if}

			<div
				bind:this={editorEl}
				contenteditable={!disabled}
				role="textbox"
				aria-multiline="true"
				aria-label="Editor Isi Laporan Kegiatan"
				tabindex={disabled ? -1 : 0}
				on:input={emitValue}
				on:keyup={refreshToolbarState}
				on:mouseup={refreshToolbarState}
				on:paste={handlePaste}
				on:keydown={handleKeyDown}
				class="word-editor-surface min-h-[280px] w-full outline-none text-[14px] leading-[1.7] text-slate-900"
				style="font-family: Arial, Helvetica, sans-serif;"
			></div>
		</div>
	</div>

	<!-- Status Footer -->
	<div
		class="flex items-center justify-end gap-3 px-3.5 py-1.5 bg-slate-50 border-t border-slate-200 text-[11px] text-slate-500"
	>
		<span class="font-medium text-slate-600">{activeFontFamily} • {activeFontSizePt}pt</span>
	</div>
</div>

<style>
	.word-editor-surface :global(p) {
		margin: 0 0 0.65rem 0;
		text-align: justify;
	}
	.word-editor-surface :global(h3) {
		font-size: 15px;
		font-weight: 700;
		color: #000000;
		margin: 0.9rem 0 0.4rem 0;
		text-align: left;
	}
	.word-editor-surface :global(ul) {
		list-style-type: disc;
		padding-left: 1.5rem;
		margin: 0.25rem 0 0.7rem 0;
	}
	.word-editor-surface :global(ol) {
		list-style-type: decimal;
		padding-left: 1.5rem;
		margin: 0.25rem 0 0.7rem 0;
	}
	.word-editor-surface :global(li) {
		margin-bottom: 0.25rem;
		text-align: justify;
	}
	.word-editor-surface :global(blockquote) {
		margin: 0.35rem 0 0.65rem 1.5rem;
		padding-left: 0.75rem;
		border-left: 2px solid #cbd5e1;
	}
</style>
