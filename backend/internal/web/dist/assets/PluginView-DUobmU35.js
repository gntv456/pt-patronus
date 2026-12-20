import{E as D}from"./index-DcOmAc8E.js";import{p as m,E as F}from"./el-empty-C6OCTpi_.js";import{v as N}from"./directive-ChcVRG1_.js";import"./vendor-V8ft6Cc5.js";import"./index-BEGqnYH1.js";import{d as W,k as A,D as Q,c as b,a as l,n as j,t as u,I as f,p as z,ad as G,G as H,r as v,b as c,V as Z,ab as J,aa as K,o as g}from"./vue-UuoMkNt6.js";import{u as O}from"./i18n-Cdx5Ynut.js";import{a as X}from"./useUrlState-D1Rulifp.js";import{u as Y}from"./useFeedback-DsniOBcm.js";import{q as ee,r as te}from"./element-icons-CeMhOUT3.js";import{_ as ne}from"./_plugin-vue_export-helper-DORNIAOK.js";import"./index-DG01hzSl.js";import"./typescript-Bp3YSIOJ.js";import"./event-CqXsDQJW.js";import"./raf-CDc9jH5b.js";import"./index-YEpVPmNy.js";import"./index-Dh4CDIdh.js";import"./validator-B_8DuiX5.js";import"./index-5cqiEwh6.js";import"./index-CpSAn_WD.js";import"./index-rGmweVH3.js";const ae={class:"page"},se={class:"head"},ie={class:"title-block"},oe={class:"title"},re={class:"meta"},le={class:"frame-shell"},ue=["title","srcdoc"],ce=W({__name:"PluginView",setup(de){const y=J(),C=K(),{t:o,locale:pe}=O(),q=Y(),h=X("tab",""),_=v(null),r=v(""),d=v(!1),w=v(null),s=c(()=>String(y.params.pluginId||"")),k=c(()=>String(y.params.viewId||"")),p=c(()=>{var e,t;return(((t=(e=_.value)==null?void 0:e.contributes)==null?void 0:t.views)||[]).find(n=>n.id===k.value)}),P=c(()=>{var e,t;return((e=p.value)==null?void 0:e.title)||((t=_.value)==null?void 0:t.name)||"Plugin View"}),R=c(()=>o("plugins.viewTitle",{name:P.value}));function E(e){const t=(e||"index.html").replace(/^\/+/,"");return t.startsWith("web/")?t.slice(4):t}function S(e){const n=E(e).split("/").filter(Boolean);if(!n.length)return`/api/v1/plugins/${encodeURIComponent(s.value)}/assets/`;const a=n[n.length-1]||"",x=(/\.[A-Za-z0-9]+$/.test(a)?n.slice(0,-1):n).map(U=>encodeURIComponent(U)).join("/"),M=x?`${x}/`:"";return`/api/v1/plugins/${encodeURIComponent(s.value)}/assets/${M}`}function T(){return`<script>
(function () {
  if (window.PTPatronus) return;
  var seq = 0;
  var pending = {};
  window.addEventListener('message', function (event) {
    if (event.origin !== 'null') return;
    var data = event.data || {};
    if (data.ptp !== 'plugin-host-result' || !data.id || !pending[data.id]) return;
    var task = pending[data.id];
    delete pending[data.id];
    if (data.ok) task.resolve(data.result || {});
    else task.reject(new Error(data.error || 'Plugin bridge failed'));
  });
  function request(method, params) {
    var id = String(++seq);
    window.parent.postMessage({ ptp: 'plugin-host', id: id, method: method, params: params || {} }, '*');
    return new Promise(function (resolve, reject) {
      pending[id] = { resolve: resolve, reject: reject };
      setTimeout(function () {
        if (!pending[id]) return;
        delete pending[id];
        reject(new Error('Plugin bridge timeout'));
      }, 30000);
    });
  }
  window.PTPatronus = {
    request: request,
    capabilities: function () { return request('capabilities'); },
    config: {
      get: function () { return request('config.get').then(function (result) { return result.config || {}; }); }
    },
    log: function (level, event, message, data) { return request('log.write', { level: level, event: event, message: message, data: data }); },
    notice: function (title, body, level) { return request('notice.send', { title: title, body: body, level: level || 'info' }); },
    publish: function (type, data) { return request('event.publish', { type: type, data: data }); },
    kv: {
      get: function (key) { return request('kv.get', { key: key }); },
      set: function (key, value) { return request('kv.set', { key: key, value: value }); },
      delete: function (key) { return request('kv.delete', { key: key }); }
    },
    sites: {
      list: function () { return request('sites.list').then(function (result) { return result.sites || []; }); }
    },
    action: function (name, input) { return request('action.invoke', { action: name, input: input || {} }); }
  };
})();
<\/script>`}function B(e,t){const n=/<head[^>]*>/i;return n.test(e)?e.replace(n,a=>`${a}
${t}`):`${t}
${e}`}function V(e,t){const n=`<base href="${t}">`,a=T(),i=/<base\b/i.test(e)?e.replace(/<base\b[^>]*>/i,n):B(e,n);return B(i,a)}async function $(e){var a;if(!((a=w.value)!=null&&a.contentWindow)||e.source!==w.value.contentWindow||e.origin!=="null")return;const t=e.data||{};if(t.ptp!=="plugin-host"||!t.id)return;const n=e.source;try{const i=await m.bridge(s.value,String(t.method||""),t.params||{});n.postMessage({ptp:"plugin-host-result",id:t.id,ok:!0,result:i},e.origin)}catch(i){n.postMessage({ptp:"plugin-host-result",id:t.id,ok:!1,error:i.message||"Bridge failed"},e.origin)}}async function I(){d.value=!0;try{if(_.value=await m.get(s.value),!p.value){r.value="",q.toast(o("apiErr.notFound"),"warning");return}const[,e]=await Promise.all([m.assetTicket(s.value),m.asset(s.value,E(p.value.path))]);r.value=V(e,S(p.value.path))}catch(e){r.value="",q.toast(e.message||o("common.loadFailed"),"error")}finally{d.value=!1}}A(()=>{window.addEventListener("message",$),h.value||(h.value="installed"),I()});function L(){C.push({name:"plugins",query:{tab:h.value}})}return Q(()=>window.removeEventListener("message",$)),(e,t)=>{const n=D,a=F,i=N;return g(),b("div",ae,[l("div",se,[l("div",ie,[j(n,{icon:u(ee),circle:"","aria-label":u(o)("common.back"),onClick:L},null,8,["icon","aria-label"]),l("div",null,[l("h2",oe,f(P.value),1),l("div",re,f(s.value)+" / "+f(k.value),1)])]),j(n,{icon:u(te),loading:d.value,onClick:I},{default:z(()=>[Z(f(u(o)("common.refresh")),1)]),_:1},8,["icon","loading"])]),G((g(),b("div",le,[r.value?(g(),b("iframe",{key:`${s.value}:${k.value}:${r.value.length}`,ref_key:"frame",ref:w,class:"plugin-frame",title:R.value,srcdoc:r.value,sandbox:"allow-scripts allow-forms allow-popups allow-modals",referrerpolicy:"no-referrer"},null,8,ue)):(g(),H(a,{key:1,description:u(o)("common.noData")},null,8,["description"]))])),[[i,d.value]])])}}}),Ve=ne(ce,[["__scopeId","data-v-c8a64373"]]);export{Ve as default};
