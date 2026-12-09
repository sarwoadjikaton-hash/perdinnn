import { chromium } from '@playwright/test';
import * as fs from 'fs';
import * as path from 'path';
import { fileURLToPath } from 'url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

async function run() {
    const edgePath = 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe';
    const browser = await chromium.launch({ 
        headless: true,
        executablePath: fs.existsSync(edgePath) ? edgePath : undefined
    });
    
    // 1440x900 viewport (standard desktop)
    const page = await browser.newPage({
        viewport: { width: 1440, height: 900 }
    });

    console.log('Navigating to http://localhost:3000/login ...');
    await page.goto('http://localhost:3000/login', { waitUntil: 'domcontentloaded' });
    await page.waitForTimeout(1500);

    // First take normal screenshot
    const outNormal = path.resolve(__dirname, '../static/test-sekjen-normal.png');
    await page.screenshot({ path: outNormal, fullPage: false });
    console.log('Saved normal screenshot:', outNormal);

    // Now hover directly over the letters of "Sekretariat Jenderal"
    const sekjenEl = await page.$('aside[aria-label="Typography Design Sekretariat Jenderal"], div[aria-label="Typography Design Sekretariat Jenderal"]');
    if (sekjenEl) {
        const box = await sekjenEl.boundingBox();
        console.log('Sekjen bounding box:', box);
        if (box) {
            // Hover at 40% height of the text (around letter K / R / N)
            await page.mouse.move(box.x + box.width * 0.65, box.y + box.height * 0.42);
            await page.waitForTimeout(600);
        }
    }

    const outHover = path.resolve(__dirname, '../static/test-sekjen-hover.png');
    await page.screenshot({ path: outHover, fullPage: false });
    console.log('Saved hover screenshot:', outHover);

    await browser.close();
}

run().catch(console.error);
