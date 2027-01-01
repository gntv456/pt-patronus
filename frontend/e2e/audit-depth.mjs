// SPDX-License-Identifier: AGPL-3.0-or-later
import {build} from 'vite'
import {chromium,webkit} from 'playwright'
import {readFileSync,writeFileSync,mkdirSync} from 'node:fs'
import {resolve,join} from 'node:path'
import {fileURLToPath} from 'node:url'
import {parse} from '@vue/compiler-sfc'
const root=fileURLToPath(new URL('../',import.meta.url))
const dir=resolve(process.argv[2]), cases=JSON.parse(readFileSync(process.argv[3]))
const ids=process.argv.slice(4).map(Number)
const tagger={name:'mark-panel',enforce:'pre', transform(src,id){
  if(!id.endsWith('.vue'))return
  const list=cases.filter(c=>id.endsWith(c.file))
  if(!list.length)return
  const ast=parse(src).descriptor.template.ast
  const changes=[]
  function walk(n){if(n.tag){const row=list.find(c=>c.line===n.loc.start.line&&c.tag===n.tag)
    if(row)changes.push([n.loc.start.offset+1+n.tag.length,row.id])}
    for(const kid of n.children||[])walk(kid)}
  walk(ast)
  for(const [i,key] of changes.reverse())src=src.slice(0,i)+` data-ux-case="${key}"`+src.slice(i)
  return src
}}
const outDir=resolve(process.argv[3],'../panel-bundle')
if(!process.env.REUSE)await build({root,logLevel:'error',plugins:[tagger],define:{__VUE_PROD_DEVTOOLS__:true},
 build:{outDir,emptyOutDir:false,target:'esnext',minify:false,cssCodeSplit:false,
 rollupOptions:{input:join(root,'e2e/panel-fixture.mjs'),output:{entryFileNames:'panel.js',assetFileNames:'[name][extname]'}}}})
const baseURL='http://127.0.0.1:18505/',engine=process.env.APPLE_ENGINE==='webkit'?webkit:chromium
const browser=await engine.launch()
mkdirSync(dir,{recursive:true})
async function run(width){
 const p=await browser.newPage({baseURL,viewport:{width,height:810},reducedMotion:'reduce',hasTouch:width<720})
 await p.route('**/*',async r=>{
  const u=new URL(r.request().url())
  if(u.origin!==new URL(baseURL).origin)return r.abort()
  if(u.pathname==='/')return r.fulfill({contentType:'text/html',body:'<!doctype html><html lang="zh-CN"><link rel="stylesheet" href="/style.css"><body><div id="app"></div><script type="module" src="/panel.js"></script></body></html>'})
  if(u.pathname.endsWith('/transfer/history'))return r.fulfill({json:{history:[],total:0,truncated:false}})
  if(u.pathname.endsWith('/workflows/actions'))return r.fulfill({json:{actions:[{type:'sample',name:'Sample',category:'demo',params:[]}]}})
  if(u.pathname.endsWith('/media/detail'))return r.fulfill({json:{result:{
    title:'样本影片',type:'movie',source:'tmdb',source_id:'movie:1',
    cast:Array.from({length:14},(_,i)=>({id:String(i+1),name:`演员 ${i+1}`})),
  }}})
  if(u.pathname.startsWith('/api/'))return r.fulfill({json:{}})
  if(!/^\/[\w./-]+$/.test(u.pathname)||u.pathname.includes('..'))return r.abort()
  return r.fulfill({path:join(outDir,u.pathname)})
 })
 await p.routeWebSocket(/.*/,()=>{})
 p.on('pageerror',e=>console.log('page',e.message.slice(0,120)))
 p.on('response',r=>{if(r.status()>=400)console.log('HTTP',r.status(),r.url().slice(0,120))})
 p.setDefaultTimeout(10000)
 await p.goto('/',{timeout:40000})
 await p.waitForFunction(()=>window.showPanel,null,{timeout:45000})
 const results=[]
 for(const c of cases){
  if(ids.length&&!ids.includes(c.id)||[3,4,5,6,7,8,9,10,11,12,13,24,25,26,37,73,85,93,116,148].includes(c.id))continue
  const row={id:c.id,width};results.push(row)
  try{
   if(c.id===204)await p.locator('.el-message:visible').first().waitFor({state:'hidden',timeout:6000})
   const state=await p.evaluate(c=>window.showPanel(c),c)
   if(c.id===134)await p.locator('.section-more').click()
   const sel=`[data-ux-case="${c.id}"]:visible`
   const panel=p.locator(sel).first()
   await panel.waitFor({state:'visible',timeout:8000})
   // A drawer can already have dimensions while its enter transition is still pending.
   await p.waitForFunction(selector=>{
     const panel=[...document.querySelectorAll(selector)].find(e=>e.getClientRects().length)
     if(!panel)return false
     const b=panel.getBoundingClientRect()
     return b.width>0&&b.height>0&&b.x>=-1&&b.y>=-1&&b.right<=innerWidth+1&&b.bottom<=innerHeight+1
   },`[data-ux-case="${c.id}"]`,{timeout:8000})
   await panel.evaluate(el=>Promise.all(el.getAnimations().filter(a=>a.effect?.getTiming().iterations!==Infinity).map(a=>a.finished.catch(()=>{}))))
   if(!(await panel.isVisible())){row.state=state;row.nodes=await p.locator('[data-ux-case]').evaluateAll(es=>es.map(e=>e.dataset.uxCase));throw Error('hidden')}
   row.info=await panel.evaluate(el=>{
    const r=el.getBoundingClientRect();const body=el.querySelector('.el-dialog__body,.el-drawer__body')||el
    const close=el.querySelector('.el-dialog__headerbtn,.el-drawer__close-btn')?.getBoundingClientRect()
    return {title:el.innerText.trim().slice(0,36),bounds:[r.x,r.y,r.width,r.height].map(Math.round),over:body.scrollWidth-body.clientWidth,close:close&&[close.width,close.height]}
   })
   await p.screenshot({path:join(dir,`${width}-${c.id}.png`)})
   if(c.id===135){
    row.contrast=[]
    for(const dark of [false,true]){
     await p.evaluate(d=>document.documentElement.classList.toggle('dark',d),dark)
     await p.waitForTimeout(200)
     const colors=await panel.locator('.media-actions button').last().evaluate(el=>{
      const rgb=s=>s.match(/\d+/g).slice(0,3).map(Number)
      const L=color=>rgb(color).map(n=>n/255).map(v=>v<=.04045?v/12.92:((v+.055)/1.055)**2.4).reduce((a,v,i)=>a+v*[.2126,.7152,.0722][i],0)
      const text=getComputedStyle(el).color,bg=getComputedStyle(el.closest('.el-dialog')).backgroundColor
      return {text,bg,ratio:+((Math.max(L(text),L(bg))+.05)/(Math.min(L(text),L(bg))+.05)).toFixed(2)}
     })
     row.contrast.push(colors)
     if(dark)await p.screenshot({path:join(dir,`${width}-dark-135.png`)})
    }
    await p.evaluate(()=>document.documentElement.classList.remove('dark'))
   }
   const key=c.id
   row.covered=[key]
   const tagged=n=>p.locator(`[data-ux-case="${n}"]:visible`).first()
   const radio=async n=>{
     const label=tagged(n).locator('label:has(input[type=radio]:not(:checked)), .el-segmented__item:not(.is-selected)').first()
     row.choice=(await label.innerText({timeout:8000})).slice(0,22)
     await label.click({timeout:8000})
     await tagged(n).locator('input[type=radio]:checked,.el-segmented__item.is-selected').first().waitFor({state:'attached',timeout:8000})
     if(n!==key)row.covered.push(n)
   }
   const expand=async n=>{
     const group=tagged(n)
     await group.locator('.el-collapse-item__header').click({timeout:8000})
     await group.locator('.el-collapse-item__content').waitFor({timeout:8000})
     row.covered.push(n)
   }
   if([38,40,60,99,100,104,115,126,156,159,201].includes(key))await radio(key)
   if(key===23){await expand(24);await radio(25);await expand(26)}
   if(key===147)await expand(148)
   if(key===36)await radio(37)
   if(key===84)await radio(85)
   if(key===92)await radio(93)
   if(key===68){
     const search=panel.locator('.store-search-input input')
     await search.fill('  qBittorrent  ')
     await panel.locator('.app-name').filter({hasText:'qBittorrent'}).first().waitFor({timeout:8000})
     if(width<680) {
       const select=panel.locator('select.compact-category')
       await select.selectOption({index:1});await select.selectOption({index:0})
     }
     await search.fill('');await panel.locator('.mode-tab').last().click()
     await panel.locator('.store-app-card--compose').first().waitFor({timeout:8000})
     row.modes=['single','compose']
   }
   if(key===72){
     const steps=tagged(73),next=panel.locator('footer .el-button--primary')
     if(!await next.isDisabled())throw Error('empty image accepted')
     await panel.locator('summary').click()
     await panel.locator('.template-card').first().waitFor()
     await panel.locator('summary').click()
     await panel.locator('.el-autocomplete input').fill('local-example:1')
     await panel.locator('.wizard-steps').click()
     row.steps=[]
     for(let i=0;i<6;i++){
       if(i>0)await next.click()
       await steps.locator('.el-step').nth(i).locator('.el-step__head.is-process').waitFor({timeout:10000})
       if(i>=2&&i<=4){
         await panel.locator('.dyn-add').click()
         await panel.locator('.dyn-remove').click()
         await panel.locator('.dyn-row').waitFor({state:'detached'})
         await panel.locator('.dyn-add').click()
         await panel.locator('.dyn-row input').first().waitFor()
       }
       const over=await panel.locator('.el-dialog__body').evaluate(el=>el.scrollWidth-el.clientWidth)
       row.steps.push({step:i+1,over})
       await p.screenshot({path:join(dir,`${width}-step-${i+1}.png`)})
     }
     if(!(await panel.locator('.confirm-section').innerText()).includes('local-example:1'))throw Error('missing image')
     for(let i=0;i<5;i++)await panel.locator('footer button').nth(1).click()
     if(await panel.locator('.el-autocomplete input').inputValue()!=='local-example:1')throw Error('lost image')
     row.covered.push(73)
   }
   if(['el-drawer','el-dialog','div'].includes(c.tag)){
     const button=panel.locator('.el-dialog__headerbtn:visible,.el-drawer__close-btn:visible,.spt-sd__close:visible').first()
     if(await button.isVisible()){await button.click({timeout:10000});row.exit='close'}
     else {await p.keyboard.press('Escape');row.exit='Escape'}
     await panel.waitFor({state:'hidden',timeout:10000})
   }
  }catch(e){row.error=e.message.split('\n')[0]}
  row.issues=await p.evaluate(()=>window.issues||['unexpected navigation'])
  if(row.error||row.issues.length||row.info?.over>1||row.steps?.some(x=>x.over>1)){
    console.log(c.id,row.error,row.issues.slice(0,2),row.nodes);process.exitCode=1
  }
  writeFileSync(join(dir,width+'.json'),JSON.stringify(results,null,2))
 }
 await p.close()
}
try{await Promise.all((process.env.WIDTH?[+process.env.WIDTH]:[360,1360]).map(run))}finally{await browser.close()}
