// Renders the pictures of the appliance ISO from artwork.html: node packaging/iso/artwork.js (needs Playwright).
const { chromium } = require('playwright')
const path = require('path')
;(async () => {
  const b = await chromium.launch()
  const shot = async (w, h, cls, ...files) => {
    const p = await b.newPage({ viewport: { width: w, height: h } })
    await p.goto('file://' + path.join(__dirname, 'artwork.html'))
    await p.evaluate((c) => (document.body.className = c), cls)
    for (const f of files) await p.screenshot({ path: path.join(__dirname, f) })
    await p.close()
  }
  await shot(640, 480, '', 'boot/splash.png')
  await shot(1024, 768, '', 'boot/grub-background.png')
  await shot(800, 75, 'b', 'initrd/usr/share/graphics/logo_debian.png', 'initrd/usr/share/graphics/logo_debian_dark.png')
  // The highlighted line in the GRUB menu: one stretched pixel.
  const p = await b.newPage({ viewport: { width: 8, height: 8 } })
  await p.setContent('<body style="margin:0;background:#22D3EE">')
  await p.screenshot({ path: path.join(__dirname, 'boot/kt_c.png') })
  await b.close()
})()
