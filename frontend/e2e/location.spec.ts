import { test, expect } from '@playwright/test'
import jsQR from 'jsqr'

// CI starts a fresh, disposable server. Leave it empty for the other workflow.
test('create a box, scan its printed label, restock and retire it', async ({page, request}) => {
  await page.goto('/')
  const dialog = page.getByRole('dialog')
  const button = (name:string) => page.getByRole('button',{name,exact:true})
  await button('创建并录入物品').click()
  await dialog.getByPlaceholder('编号，例如 A01').fill('QR-01')
  await button('创建并继续录入').click()
  await dialog.locator('textarea').fill('六轴传感器')
  await dialog.getByRole('spinbutton').fill('6')
  await button('录入库存').click()
  await expect(page.locator('tbody')).toContainText('六轴传感器')
  const [item] = await (await request.get('/api/search?q=六轴传感器')).json()
  expect(item.quantity).toBe(6)
  const id = item.location_id
  await button('收纳位置').click()
  await button('二维码标签').click()
  await expect(dialog).toContainText('仅限本机')
  const address = dialog.getByLabel('扫码访问地址')
  for (const invalid of ['javascript:void(0)','http://user:secret@example.org','http://host/path','http://host?q=1']) {
    await address.fill(invalid)
    await expect(dialog.locator('img')).toHaveCount(0)
  }
  await address.fill('http://192.168.1.10:8080')
  await expect(dialog.locator('code')).toHaveText('http://192.168.1.10:8080/?location='+id)
  await address.fill(new URL(page.url()).origin)
  const pending = page.waitForEvent('download')
  await button('下载 PNG 标签').click()
  const png = await pending
  expect(png.suggestedFilename()).toBe('EmbedStock-QR-01.png')
  const bytes:Buffer[] = []
  for await (const chunk of await png.createReadStream()) bytes.push(chunk)
  const pixels = await page.evaluate(async (base64) => {
    const image = new Image()
    image.src = 'data:image/png;base64,' + base64
    await image.decode()
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 320
    const ctx = canvas.getContext('2d')!
    ctx.drawImage(image,0,0,320,320)
    return Array.from(ctx.getImageData(0,0,320,320).data)
  },Buffer.concat(bytes).toString('base64'))
  const url = jsQR(new Uint8ClampedArray(pixels),320,320)?.data
  expect(url).toBe(new URL('/?location='+id,page.url()).href)
  await page.keyboard.press('Escape')
  await button('编辑收纳盒').click()
  await dialog.getByPlaceholder('编号，例如 A01').fill('QR-02')
  await button('保存').click()
  await expect(dialog).not.toBeVisible()
  const other = await (await request.post('/api/locations',{data:{code:'AA'}})).json()
  await request.post('/api/batch',{data:{location_id:other.id,names:['别处的物品']}})
  await page.setViewportSize({width:360,height:780})
  await page.goto(url!)
  await expect(page.locator('h1')).toHaveText('QR-02')
  await expect(page.locator('tbody tr')).toHaveCount(1)
  await expect(page.locator('tbody')).toContainText('六轴传感器')
  await button('添加物品').click()
  await expect(dialog.locator('select')).toHaveValue(String(id))
  await dialog.locator('textarea').fill('新器件')
  await button('录入库存').click()
  await expect(page.locator('tbody tr')).toHaveCount(2)
  expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBeTruthy()
  for (const row of await (await request.get('/api/search')).json()) {
    if (![id,other.id].includes(row.location_id)) continue
    expect((await request.delete('/api/stock/'+row.id+'/'+row.location_id,{data:{previous:{mode:row.mode,quantity:row.quantity}}})).ok()).toBeTruthy()
    expect((await request.delete('/api/items/'+row.id)).ok()).toBeTruthy()
  }
  for (const key of [id,other.id]) expect((await request.delete('/api/locations/'+key)).ok()).toBeTruthy()
  await page.reload()
  await expect(page.getByText('找不到这个收纳盒')).toBeVisible()
  await expect(page.locator('tbody tr')).toHaveCount(0)
})
