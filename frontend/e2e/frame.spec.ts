import {expect,test} from '@playwright/test'

test('window commands only appear inside the desktop host',async({page})=>{
  await page.goto('/')
  await expect(page.getByRole('button',{name:'全部物品'})).toBeVisible()
  await expect(page.locator('.window-controls')).toHaveCount(0)

  const commands:string[]=[]
  await page.exposeFunction('postCommand',(value:string)=>commands.push(value))
  await page.addInitScript(()=>{
    const host=new EventTarget()
    Object.assign(host,{postMessage:(value:string)=>{
      void (window as Window & {postCommand?:(value:string)=>void}).postCommand?.(value)
      if (value==='maximize') host.dispatchEvent(new MessageEvent('message',{data:'maximized'}))
    }})
    Object.assign((window as Window & {chrome?:object}).chrome ??= {},{webview:host})
  })
  await page.reload()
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
