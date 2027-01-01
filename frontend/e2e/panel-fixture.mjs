// SPDX-License-Identifier: AGPL-3.0-or-later
// Test-only, mounted in an isolated Vite browser. Never imported by the app.
import { createApp, h, reactive, ref, nextTick } from 'vue'
import { createPinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import { ElConfigProvider } from 'element-plus'
import zh from 'element-plus/es/locale/lang/zh-cn'
import { i18n, i18nBoot } from '@/i18n'
import { a11yButton } from '@/directives/a11yButton'
import { useAuthStore } from '@/stores/auth'
import '@/styles/tokens.css'
import '@/styles/glass.css'
import '@/styles/dialog.css'
import '@/styles/modern.css'
import '@/styles/panels.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
await i18nBoot
const modules = import.meta.glob('/src/**/*.vue')
const sample = {name:'样本库',title:'样本记录',id:1,site_name:'样本站点',type:'qb',url:'http://localhost',state:'paused',ratio:1,progress:1,source_id:'movie:1',hash:'sample',label:'示例'}
const overrides = {
  204:{runResult:{state:'success',duration_ms:7,result:'OK',node_executions:[{node_name:'Sample',status:'success',duration_ms:7}]}},
  19:{modelValue:true},20:{modelValue:[]},21:{modelValue:true},
  50:{actionRow:sample},48:{visible:true,activeDialog:{kind:'remove',torrents:[],hashes:[]}},49:{visible:true},
  60:{formVisible:true,form:{format:"yaml"}},70:{visible:true},96:{card:sample},115:{showOrganize:true},126:{dialogVisible:true},
  132:{detail:{...sample,members:[]}},133:{detail:sample},
  135:{libsServer:sample,libs:[{id:1,name:'纪录片',type:'movie'}]},136:{libsServer:sample},137:{detail:sample},141:{previewTarget:sample},
  148:{visible:true}, 147:{visible:true},
}
let app
window.showPanel = async ({id,file,key}) => {
  app?.unmount()
  window.issues=[]
  const component=(await modules[file.replace('frontend/','/')]()).default
  const props=reactive({}),host=ref()
  const fields={row:sample,downloaders:[sample],categories:[],results:[],sites:[sample],records:[],recordsWindow:{truncated:false,shown:0},
    notif:Object.fromEntries('apprise discord email gotify lark mqtt ntfy pushdeer pushplus serverchan slack workwechat wxpusher'.split(' ').map(k=>[k,{}])),
    secretPlaceholder:()=>'',testResults:[],marketSources:[],marketCategories:[],marketSourceDraft:[],instances:[],filteredMarketPlugins:[],marketView:'all',
    untitledFields:[],expanded:[],syncTasks:[],dirTags:[],sortRules:{resolution:{}},identifyWords:[],sharedRepos:[],configs:[],history:[],
    downloader:sample, target:sample, site:sample, spec:{...sample,fields:[]},form:{},
    titledGroups:[{name:'基础',fields:[{key:'title',label:'名称',type:'string'}]}],
    completedTorrents:[sample],torrents:[sample],selectedTorrents:[sample],items:[sample],labels:{title:'来源确认'},container:'样本容器'}
  const init={...overrides[id]}
  if(!key?.includes('.') && !key?.includes('!') && key && ![38,40,96,100,104,115,156,159,201].includes(id))init[key]=true
  for(const [k,opt] of Object.entries(component.props||{})) {
    if(k in fields)props[k]=fields[k]
    else if(opt?.required){
      const type=opt.type
      props[k]=type===Boolean?false:type===Array?[]:type===String?'示例':type===Number?1:type===Function?()=>{}:{}
    }
    if(k in init)props[k]=init[k]
    props['onUpdate:'+k]=v=>{props[k]=v}
  }
  props.onClose=()=>{for(const k of ['card','visible','modelValue'])if(k in props)props[k]=k==='card'?null:false}
  const router=createRouter({history:createMemoryHistory(),routes:[{path:'/:pathMatch(.*)*',component:{render:()=>null}}]})
  app=createApp({render:()=>h(ElConfigProvider,{locale:zh},{default:()=>h(component,{...props,ref:host})})})
  app.use(createPinia()).use(i18n).use(router).directive('a11y-button',a11yButton)
  if (id === 134) await router.push('/media-detail?source=tmdb&id=movie:1')
  useAuthStore().user={id:1,username:'Sample',is_admin:true}
  app.config.errorHandler=e=>window.issues.push(e.message)
  app.config.warnHandler=()=>{}
  app.mount('#app')
  await nextTick()
  const state=host.value.$.setupState
  if (id === 134) return [] // Open the full cast from the visible page control.
  for(const [k,v] of Object.entries(init))if(!(k in (component.props||{}))&&k in state)state[k]=v
  await nextTick()
  return Object.keys(state).filter(k=>/visible|open|show|dialog|active|tab|mode/i.test(k))
}
