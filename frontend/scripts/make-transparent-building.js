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
    const page = await browser.newPage();

    const rawImgPath = path.resolve(__dirname, '../static/gedung-kemnaker-raw.jpg');
    const imgBase64 = fs.readFileSync(rawImgPath).toString('base64');
    const dataUrl = `data:image/jpeg;base64,${imgBase64}`;

    const htmlContent = `
    <!DOCTYPE html>
    <html>
    <head>
      <meta charset="utf-8">
      <style>
        body { margin: 0; padding: 0; background: transparent; }
        canvas { display: block; }
      </style>
    </head>
    <body>
      <canvas id="c"></canvas>
      <script>
        const img = new Image();
        img.onload = () => {
          const c = document.getElementById('c');
          const ctx = c.getContext('2d');

          // Target dimensions: 1920 x 820
          c.width = 1920;
          c.height = 820;

          // Source crop: focus on the Kemnaker main building
          // In raw image (2128 x 1196):
          // sx = 40, sy = 55, sw = 1960, sh = 840
          ctx.drawImage(img, 40, 55, 1960, 840, 0, 0, c.width, c.height);

          const imgData = ctx.getImageData(0, 0, c.width, c.height);
          const data = imgData.data;

          // Define roofline function y = getRoofY(x)
          // Based on the architectural line of the building in this 1920x820 frame:
          function getRoofY(x) {
            if (x < 120) return 90;
            if (x < 350) return 82 - (x - 120) * (12 / 230); // slopes 82 -> 70
            if (x < 850) return 70 - (x - 350) * (15 / 500); // slopes 70 -> 55
            if (x < 1350) return 55 - (x - 850) * (5 / 500); // slopes 55 -> 50
            if (x < 1780) return 48; // Kemnaker RI sign area
            return 52;
          }

          for (let y = 0; y < c.height; y++) {
            for (let x = 0; x < c.width; x++) {
              const idx = (y * c.width + x) * 4;
              const roofY = getRoofY(x);

              let alphaFactor = 1.0;

              // 1. Sky removal above roofline
              if (y < roofY) {
                // completely transparent above the building roof
                alphaFactor = 0;
              } else if (y < roofY + 12) {
                // soft feather along roofline (12px antialiasing)
                alphaFactor *= (y - roofY) / 12;
              }

              // 2. Left side softening (fade out clutter / red roof on far left)
              if (x < 240) {
                const leftFade = x / 240;
                alphaFactor *= Math.pow(leftFade, 1.4);
              }

              // 3. Right side softening
              if (x > c.width - 200) {
                const rightFade = (c.width - x) / 200;
                alphaFactor *= Math.pow(rightFade, 1.4);
              }

              // 4. Bottom organic fade into background (from y=440 to y=800)
              if (y > 440) {
                const bottomFade = Math.max(0, 1 - (y - 440) / (c.height - 440));
                // Smooth easeInOut curve
                alphaFactor *= Math.pow(bottomFade, 1.35);
              }

              // 5. Enhance Kemnaker blue glass vibrancy and clarity
              if (alphaFactor > 0.05) {
                // Boost blue/cyan architectural tone slightly
                data[idx] = Math.max(0, Math.min(255, data[idx] * 0.95)); // slight red suppression
                data[idx + 1] = Math.max(0, Math.min(255, data[idx + 1] * 1.02));
                data[idx + 2] = Math.max(0, Math.min(255, data[idx + 2] * 1.08 + 6)); // cyan-blue boost
              }

              data[idx + 3] = Math.round(data[idx + 3] * alphaFactor);
            }
          }

          ctx.putImageData(imgData, 0, 0);
          window.__READY__ = true;
        };
        img.src = "${dataUrl}";
      </script>
    </body>
    </html>
    `;

    await page.setContent(htmlContent);
    await page.waitForFunction(() => window.__READY__ === true);

    const canvasHandle = await page.$('#c');
    
    // Save transparent PNG
    const outPngPath = path.resolve(__dirname, '../static/gedung-kemnaker.png');
    await canvasHandle.screenshot({
        path: outPngPath,
        omitBackground: true,
        type: 'png'
    });
    console.log('Saved transparent PNG:', outPngPath);

    // Save as WebP via canvas.toDataURL('image/webp', 0.92)
    const webpDataUrl = await page.evaluate(() => {
        const c = document.getElementById('c');
        return c.toDataURL('image/webp', 0.92);
    });
    const webpBase64 = webpDataUrl.replace(/^data:image\/webp;base64,/, '');
    const outWebpPath = path.resolve(__dirname, '../static/gedung-kemnaker.webp');
    fs.writeFileSync(outWebpPath, Buffer.from(webpBase64, 'base64'));
    console.log('Saved transparent WebP:', outWebpPath);

    await browser.close();
}

run().catch(console.error);
