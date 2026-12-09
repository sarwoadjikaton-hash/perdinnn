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
    
    // Desktop 1440x900
    const page = await browser.newPage({
        viewport: { width: 1440, height: 900 }
    });

    console.log('Navigating to http://localhost:3000/login ...');
    await page.goto('http://localhost:3000/login', { waitUntil: 'domcontentloaded' });
    await page.waitForTimeout(1500);

    // Find the vertical typography element
    const asideEl = await page.$('aside[aria-label="Typography Design Sekretariat Jenderal"]');
    if (asideEl) {
        const box = await asideEl.boundingBox();
        console.log('Typography bounding box:', box);
        if (box) {
            // Hover directly in the middle of the vertical text (e.g. over letter "J" or "E")
            await page.mouse.move(box.x + box.width / 2, box.y + box.height * 0.45);
            await page.waitForTimeout(500);
        }
    }

    const outDesktop = path.resolve(__dirname, '../static/test-vertical-typography.png');
    await page.screenshot({ path: outDesktop, fullPage: false });
    console.log('Saved screenshot:', outDesktop);

    await browser.close();
}

run().catch(console.error);
