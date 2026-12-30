import {expect,test} from '@playwright/test'

test('window commands only appear inside the desktop host',async({page})=>{
  await page.goto('/')
  await expect(page.getByRole('button',{name:'全部物品'})).toBeVisible()
  await expect(page.locator('.window-controls')).toHaveCount(0)

  const commands:string[]=[]
  await page.route('**/api/window/*',async route=>{
    const request=route.request()
    expect(request.method()).toBe('POST')
    expect(request.headers()['x-embedstock-window']).toBe('test-key')
    const command=request.url().split('/').pop()!
    commands.push(command)
    await route.fulfill({status:204})
    if(command==='maximize') await page.evaluate(()=>{
      const host=(window as Window & {chrome?:{webview?:EventTarget}}).chrome?.webview
      host?.dispatchEvent(new MessageEvent('message',{data:'maximized'}))
    })
  })
  await page.addInitScript(()=>{
    const host=new EventTarget()
    Object.assign((window as Window & {chrome?:object}).chrome ??= {},{webview:host})
  })
  await page.evaluate(()=>{location.hash='window=test-key'})
  await page.reload()
  await expect.poll(()=>commands).toEqual(['ready'])
  const button=(name:string)=>page.getByRole('button',{name,exact:true})
  await page.locator('.brand').dblclick()
  await expect(button('还原')).toBeVisible()
  await expect(page.locator('.resize')).toHaveCount(0)
  await button('创建收纳盒').first().click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await button('最小化').click()
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toBeHidden()
  await button('关闭应用').click()
  await expect.poll(()=>commands).toEqual(['ready','maximize','minimize','close'])
})
