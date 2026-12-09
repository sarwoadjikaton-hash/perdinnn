const HTML_TAG_REGEX = /<\s*(p|div|br|b|strong|i|em|u|s|strike|del|ul|ol|li|h[1-6]|blockquote|span|font)\b[^>]*>/i;

export function looksLikeHtml(value: string): boolean {
	return HTML_TAG_REGEX.test(value || '');
}

export function extractPlainText(value: string): string {
	if (!value) return '';
	if (!looksLikeHtml(value)) return value.trim();
	return value
		.replace(/<\s*br\s*\/?>/gi, '\n')
		.replace(/<\/\s*(p|div|li|h[1-6]|blockquote)\s*>/gi, '\n')
		.replace(/<[^>]+>/g, '')
		.replace(/&nbsp;/gi, ' ')
		.replace(/&amp;/gi, '&')
		.replace(/&lt;/gi, '<')
		.replace(/&gt;/gi, '>')
		.replace(/&quot;/gi, '"')
		.replace(/&#39;/gi, "'")
		.replace(/\s+\n/g, '\n')
		.replace(/\n{3,}/g, '\n\n')
		.trim();
}

export function countReportWords(value: string): number {
	const plain = extractPlainText(value);
	if (!plain) return 0;
	return plain
		.split(/\s+/)
		.filter((w) => w.length > 0).length;
}

export function plainTextToInitialHtml(value: string): string {
	if (!value || !value.trim()) return '';
	if (looksLikeHtml(value)) return value;
	const lines = value.replace(/\r\n/g, '\n').split('\n');
	const paragraphs = lines
		.map((line) => line.trim())
		.filter((line) => line.length > 0)
		.map((line) => {
			const escaped = line
				.replace(/&/g, '&amp;')
				.replace(/</g, '&lt;')
				.replace(/>/g, '&gt;');
			return `<p>${escaped}</p>`;
		});
	return paragraphs.join('');
}

const ALLOWED_TAGS = new Set([
	'P',
	'DIV',
	'BR',
	'B',
	'STRONG',
	'I',
	'EM',
	'U',
	'S',
	'STRIKE',
	'DEL',
	'UL',
	'OL',
	'LI',
	'H1',
	'H2',
	'H3',
	'H4',
	'BLOCKQUOTE',
	'SPAN',
	'FONT'
]);

/**
 * Cleans pasted or edited HTML so only Word-compatible formatting survives
 * (paragraphs, bold, italic, underline, strikethrough, headings, lists, alignment, font size, indent).
 */
export function sanitizeWordHtml(rawHtml: string): string {
	if (typeof document === 'undefined') return rawHtml;
	const container = document.createElement('div');
	container.innerHTML = rawHtml;

	const cleanNode = (node: Node): Node | null => {
		if (node.nodeType === Node.TEXT_NODE) {
			return document.createTextNode(node.textContent || '');
		}
		if (node.nodeType !== Node.ELEMENT_NODE) {
			return null;
		}
		const el = node as HTMLElement;
		const tag = el.tagName.toUpperCase();
		if (tag === 'SCRIPT' || tag === 'STYLE' || tag === 'META' || tag === 'LINK') {
			return null;
		}

		if (!ALLOWED_TAGS.has(tag)) {
			const frag = document.createDocumentFragment();
			for (const child of Array.from(el.childNodes)) {
				const cleaned = cleanNode(child);
				if (cleaned) frag.appendChild(cleaned);
			}
			return frag;
		}

		const targetTag = tag === 'H1' || tag === 'H2' || tag === 'H4' ? 'h3' : tag.toLowerCase();
		const out = document.createElement(targetTag);

		// Preserve safe inline styles (text-align, font-family, font-size, margin-left)
		const safeStyles: string[] = [];
		const align = el.style?.textAlign || el.getAttribute('align') || '';
		if (['left', 'center', 'right', 'justify'].includes(align.toLowerCase())) {
			safeStyles.push(`text-align: ${align.toLowerCase()}`);
		}
		const fontFamily = el.style?.fontFamily || el.getAttribute('face') || '';
		if (fontFamily && /^[a-zA-Z0-9\s,'"-]+$/.test(fontFamily.trim())) {
			safeStyles.push(`font-family: ${fontFamily.trim()}`);
		}
		const fontSize = el.style?.fontSize || '';
		if (fontSize && /^(\d+(\.\d+)?(px|pt)|small|medium|large)$/i.test(fontSize.trim())) {
			safeStyles.push(`font-size: ${fontSize.trim()}`);
		}
		const marginLeft = el.style?.marginLeft || el.style?.paddingLeft || '';
		if (marginLeft && /^\d+(\.\d+)?px$/i.test(marginLeft.trim())) {
			safeStyles.push(`margin-left: ${marginLeft.trim()}`);
		}
		if (safeStyles.length > 0) {
			out.setAttribute('style', safeStyles.join('; '));
		}
		if (tag === 'FONT') {
			const sz = el.getAttribute('size');
			if (sz && /^[1-7]$/.test(sz)) {
				out.setAttribute('size', sz);
			}
			const face = el.getAttribute('face');
			if (face && /^[a-zA-Z0-9\s,'"-]+$/.test(face.trim())) {
				out.setAttribute('face', face.trim());
			}
		}

		for (const child of Array.from(el.childNodes)) {
			const cleaned = cleanNode(child);
			if (cleaned) out.appendChild(cleaned);
		}
		return out;
	};

	const cleanedRoot = document.createElement('div');
	for (const child of Array.from(container.childNodes)) {
		const cleaned = cleanNode(child);
		if (cleaned) cleanedRoot.appendChild(cleaned);
	}
	return cleanedRoot.innerHTML;
}
