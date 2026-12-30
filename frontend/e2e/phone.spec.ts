import { test, expect } from '@playwright/test'
import jsQR from 'jsqr'

// The desktop page talks to the loopback server. The phone is a second
// browser that reaches the same server through the computer's LAN address.
test('pair a phone from the desktop, then revoke it', async ({page, browser, request}) => {
  await page.goto('/')
  const dialog = page.getByRole('dialog')
  const button = (name:string) => page.getByRole('button',{name,exact:true})
  await button('手机访问').click()
  await expect(button('开启手机访问')).toBeFocused()
  await button('开启手机访问').click()
  await expect(button('关闭手机访问')).toBeVisible()
  const {enabled, links} = await (await request.get('/api/access')).json()
  expect(enabled).toBe(true)

  // A machine without a private network address has nothing to pair with.
  if (links.length) {
    const origin = new URL(links[0]).origin
    const code = dialog.getByRole('img',{name:'手机配对二维码'})
    if (links.length > 1) await dialog.locator('select').selectOption(links[0])
    const shot = (await code.screenshot({scale:'css'})).toString('base64')
    const {pixels, width, height} = await page.evaluate(async base64 => {
      const image = new Image()
      image.src = 'data:image/png;base64,' + base64
      await image.decode()
      const canvas = document.createElement('canvas')
      canvas.width = image.width
      canvas.height = image.height
      const ctx = canvas.getContext('2d')!
      ctx.drawImage(image,0,0)
      return {pixels:Array.from(ctx.getImageData(0,0,image.width,image.height).data), width:image.width, height:image.height}
    },shot)
    expect(jsQR(new Uint8ClampedArray(pixels),width,height)?.data).toBe(links[0])
    await page.keyboard.press('Escape')

    // Box labels default to the address a phone can open, even when this
    // browser remembers a label made for the computer itself.
    const box = await (await request.post('/api/locations',{data:{code:'LAN-01'}})).json()
    await page.evaluate(() => localStorage.setItem('labelOrigin',location.origin))
    await page.reload()
    await button('收纳位置').click()
    await button('二维码标签').click()
    await expect(dialog.getByLabel('扫码访问地址')).toHaveValue(origin)
    await expect(dialog.locator('code')).toHaveText(origin+'/?location='+box.id)
    await page.keyboard.press('Escape')
    await page.evaluate(() => localStorage.setItem('labelOrigin','http://stock.example:8080'))
    await button('二维码标签').click()
    await expect(dialog.getByLabel('扫码访问地址')).toHaveValue('http://stock.example:8080')
    await page.keyboard.press('Escape')
    expect((await request.delete('/api/locations/'+box.id)).ok()).toBeTruthy()

    const phone = await browser.newContext({viewport:{width:360,height:780}})
    const tab = await phone.newPage()
    expect((await tab.goto(origin+'/?location=1'))!.status()).toBe(401)
    await expect(tab.locator('h1')).toHaveText('这台设备还没有配对')
    expect((await phone.request.get(origin+'/api/locations')).status()).toBe(401)
    expect((await tab.goto(origin+'/pair?token=00000000000000000000000000000000'))!.status()).toBe(403)

    await tab.goto(links[0])
    await expect(tab).toHaveURL(origin+'/')
    await expect(tab.locator('h1')).toHaveText('全部物品')
    expect((await phone.request.post(origin+'/api/locations',{data:{code:'PHONE-01'}})).ok()).toBeTruthy()
    // Paired phones use the inventory but cannot manage access.
    await expect(tab.getByRole('button',{name:'手机访问'})).toHaveCount(0)
    await expect(tab.getByRole('button',{name:'退出程序'})).toHaveCount(0)
    expect((await phone.request.get(origin+'/api/access')).status()).toBe(404)
    expect((await phone.request.post(origin+'/api/window/close')).status()).toBe(404)
    expect((await phone.request.put(origin+'/api/access',{data:{enabled:false}})).ok()).toBeFalsy()
    expect((await (await request.get('/api/access')).json()).enabled).toBe(true)
    const [created] = (await (await request.get('/api/locations')).json()).filter((l:{code:string}) => l.code === 'PHONE-01')
    expect((await request.delete('/api/locations/'+created.id)).ok()).toBeTruthy()

    await page.reload()
    await button('手机访问').click()
    page.once('dialog',d => d.accept())
    await button('关闭手机访问').click()
    await expect(button('开启手机访问')).toBeVisible()
    await expect(phone.request.get(origin+'/api/locations')).rejects.toThrow()
    await phone.close()
  } else {
    page.once('dialog',d => d.accept())
    await button('关闭手机访问').click()
    await expect(button('开启手机访问')).toBeVisible()
  }
  expect(await (await request.get('/api/access')).json()).toEqual({enabled:false,links:[]})
})
