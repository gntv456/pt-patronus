// SPDX-License-Identifier: AGPL-3.0-or-later
// Run against a disposable acceptance database. All storage reads and writes are intercepted.
import { chromium, webkit } from 'playwright'
import assert from 'node:assert/strict'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2])
mkdirSync(dir, {recursive:true})
const browser=await (process.env.APPLE_ENGINE==='webkit'?webkit:chromium).launch()
async function check(width){
  const p=await browser.newPage({viewport:{width,height:820},hasTouch:width<700,baseURL:'http://127.0.0.1:18489',
    storageState:fileURLToPath(new URL('./.auth/state.json',import.meta.url)),reducedMotion:'reduce'})
  const log={width,passed:[],errors:[],writes:[],covered:[],dialogs:[]}
  const pass=(name,cond=true)=>{assert.ok(cond,name);log.passed.push(name)}
  p.on('pageerror',e=>log.errors.push(e.name))
  const folder={path:'/movies',is_dir:true,name:'电影'}
  const entries=[folder,{path:'/readme.txt',name:'readme.txt',size:1252},{path:'/episode.srt',name:'episode.srt',size:127000}]
  let fail=false,delay
  await p.route('**/api/v1/storages**',async r=>{
    const u=new URL(r.request().url()),action=u.pathname.split('/').pop()
    if(r.request().method()!=='GET'&&action!=='test')log.writes.push([action,u.searchParams.get('dst')])
    if(action==='files'&&fail)return r.fulfill({json:{entries:[],error:'样本目录暂不可用'}})
    if(action==='files'&&delay)await delay
    return r.fulfill({json:{ok:true,storages:[{id:8,name:'家庭媒体库',type:'local',base_path:'/'}],entries,content:'Example text'}})
  })
  await p.route('**/api/v1/cloud/drives**',r=>r.fulfill({json:{ok:true,drives:[{id:9,name:'云盘样本',type:'115',root_path:'/media'}],files:[{...folder,path:'/media/movies'}]}}))
  const el=s=>p.locator(s).first(),shot=k=>p.screenshot({path:join(dir,width+'-'+k+'.png')})
  const click=async l=>width<700?l.tap():l.click()
  const dialog=el('.el-dialog:visible')
  const opened=async (id,name)=>{
    await dialog.waitFor()
    const header=dialog.locator('.el-dialog__header')
    const title=(await header.innerText()).trim()
    assert.ok(title.includes(name),title+' expected '+name)
    const bounds=await dialog.boundingBox()
    pass('open '+title,bounds.x>=0&&bounds.x+bounds.width<=width+1&&bounds.y>=0&&bounds.y+bounds.height<=821)
    log.dialogs.push({id,title,bounds});log.covered.push(id)
  }
  const close=async ()=>{
    await click(dialog.locator('.el-dialog__headerbtn'));await dialog.waitFor({state:'hidden'})
  }
  const menu=async label=>{
    const btn=p.getByRole('button',{name:'更多 · readme.txt',exact:true})
    await click(btn)
    const item=p.getByRole('menuitem',{name:label,exact:true})
    await click(item)
  }
  try {
    p.setDefaultTimeout(5500)
    await p.goto('/files',{timeout:18000})
    await el('.file-item').waitFor()
    pass('list fits',await el('.fm-files').evaluate(e=>e.scrollWidth<=e.clientWidth+1))
    await shot('list')
    await click(el('.sb-actions button'));await opened(3,'存储')
    const types=dialog.locator('label.el-radio')
    for(const type of await types.all()){
      await click(type);assert.ok(await type.locator('input').isChecked())
    }
    pass('six storage types',await types.count()===6);log.covered.push(4);await close()
    await click(el('.tb-actions button'));await opened(5,'文件夹');await close()
    for(const [label,id] of [['重命名',6],['移动',7],['复制',7],['编辑',9],['权限',12],['预览',13]]){
      await menu(label);await opened(id,label)
      if(id===9)await dialog.locator('textarea').waitFor()
      if(id===13)await dialog.getByText('Example text').waitFor()
      if(id===12){
        await dialog.locator('input').fill('758')
        await click(dialog.locator('footer .el-button--primary'))
        await el('.el-message--warning').waitFor();pass('invalid octal rejected',!log.writes.length)
      }
      await close()
    }
    await p.locator('.el-message--warning').waitFor({state:'hidden'})
    const first=p.locator('.file-item .el-checkbox').first()
    await click(first);await el('.batch-bar').waitFor();await click(el('.batch-bar button:last-child'))
    pass('selection cleared',!await first.locator('input').isChecked())
    await click(el('.tb-actions button[title]'));await el('.file-items.grid').waitFor();await shot('grid')
    await menu('压缩');await opened(10,'压缩')
    await click(dialog.locator('label.el-radio').last());await dialog.locator('.el-input-group__append').getByText('.zip',{exact:true}).waitFor({timeout:1000}).catch(async()=>assert.equal((await dialog.locator('.el-input-group__append').innerText()).trim(),'.zip'))
    await shot('zip');log.covered.push(11)
    const name=dialog.locator('.el-input__inner');await name.fill('自定义')
    for(const i of [0,1]){await click(dialog.locator('label.el-radio').nth(i));assert.equal(await name.inputValue(),'自定义')}
    pass('cancelled dialogs made no writes',!log.writes.length)
    await click(dialog.locator('footer .el-button--primary'));await dialog.waitFor({state:'hidden'})
    assert.deepEqual(log.writes,[['archive','/自定义.zip']]);pass('submitted custom ZIP destination')
    fail=true;await click(el('.tb-actions button:last-child[title]'));await el('.fm-files .load-failure').waitFor()
    pass('error does not claim empty',!(await el('.grid-empty').isVisible()));await shot('retry')
    fail=false;await click(el('.fm-files .load-failure button'));await el('.file-item').waitFor();pass('retry restores files')
    let release;delay=new Promise(res=>{release=res})
    const slow=p.waitForRequest('**/storages/8/files**')
    await click(el('.tb-actions button:last-child[title]'));await slow
    try{await click(p.locator('.sb-select').filter({hasText:'云盘样本'}));await el('.file-item').waitFor()}
    finally{release()}
    await p.waitForLoadState('networkidle',{timeout:4000})
    pass('stale result ignored',await p.locator('.file-item').count()===1&&!await el('.file-more').isVisible())
    pass('cloud root disables up',await el('.fm-toolbar button').isDisabled())
    await click(el('.file-item .el-button'));await opened(8,'STRM');await close()
    assert.equal(log.writes.length,1)
  }catch(e){console.log(width,e.message.slice(0,400));log.errors.push(e.message.split('\n')[0]);await shot('failure')}
  finally{await p.close();writeFileSync(join(dir,width+'.json'),JSON.stringify(log,null,2));console.log(width,log.passed.length,log.errors);if(log.errors.length)process.exitCode=1}
}
try{await Promise.all([360,1360].map(check))}finally{await browser.close()}
