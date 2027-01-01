// SPDX-License-Identifier: AGPL-3.0-or-later
// Exercise production menu links against intercepted local Docker responses.
import {chromium,webkit} from 'playwright'
import {mkdirSync,writeFileSync} from 'node:fs'
import {join,resolve} from 'node:path'
import {fileURLToPath} from 'node:url'
import assert from 'node:assert/strict'
const out=resolve(process.argv[2]);mkdirSync(out,{recursive:true})
const browser=await (process.env.APPLE_ENGINE==='webkit'?webkit:chromium).launch()
const results=[]
try{
for(const width of [360,1360]){
 const p=await browser.newPage({viewport:{width,height:810},hasTouch:width===360,baseURL:'http://127.0.0.1:18489',
  storageState:fileURLToPath(new URL('./.auth/state.json',import.meta.url)),reducedMotion:'reduce'})
 const row={width,writes:0,errors:[],steps:[]};results.push(row)
 p.setDefaultTimeout(14000)
 p.on('pageerror',e=>row.errors.push(e.name))
 const shot=name=>p.screenshot({path:join(out,`${width}-${name}.png`)})
 const click=l=>width===360?l.tap():l.click()
 await p.route('**/api/v1/ops/docker/**',r=>{
  if(r.request().method()!=='GET')row.writes++
  return r.fulfill({json:{available:true,stats:[],containers:[{ID:'demo',Names:'demo',Image:'demo',State:'running',Status:'Up',Ports:''}],networks:[],images:[],volumes:[]}})
 })
 try{
  await p.goto('/ops-center?tab=docker',{timeout:30000})
  const actions=p.locator('.cards-actions:visible').first()
  await click(actions.locator('.el-button--success'))
  const store=p.locator('.app-store-dialog:visible');await store.waitFor();await shot('store')
  await store.locator('.store-search-input input').fill(' qBittorrent ')
  await store.locator('.app-name').filter({hasText:'qBittorrent'}).first().waitFor()
  row.search=true
  await click(store.locator('.el-dialog__headerbtn'));await store.waitFor({state:'hidden'})
  await click(actions.locator('.el-button--primary'))
  const w=p.locator('.create-wizard-dialog:visible');await w.waitFor();await shot('wizard')
  const next=w.locator('footer .el-button--primary')
  assert.ok(await next.isDisabled())
  await w.locator('.el-autocomplete input').fill('sample:1');await click(w.locator('.el-dialog__title'))
  for(let step=0;step<6;step++){
   if(step)await click(next)
   await w.locator('.el-step').nth(step).locator('.el-step__head.is-process').waitFor()
   if(step>=2&&step<=4){
    await click(w.locator('.dyn-add'));await w.locator('.dyn-row').waitFor();await shot('row'+step)
    await click(w.locator('.dyn-remove'));await w.locator('.dyn-row').waitFor({state:'detached'})
   }
   const overflow=await w.locator('.el-dialog__body').evaluate(e=>e.scrollWidth-e.clientWidth)
   row.steps.push({step:step+1,overflow});assert.ok(overflow<=1)
  }
  assert.ok((await w.locator('.confirm-section').innerText()).includes('sample:1'))
  await click(w.locator('footer button').first());await w.waitFor({state:'hidden'})
  row.cancelled=true;assert.equal(row.writes,0)
 }catch(e){console.log(width,e.message.slice(0,260));row.errors.push(e.message.split('\n')[0]);await shot('failure');process.exitCode=1}
 finally{await p.close()}
}
}finally{writeFileSync(join(out,'wizard.json'),JSON.stringify(results,null,2));await browser.close()}
