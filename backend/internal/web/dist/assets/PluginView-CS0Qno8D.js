import{E as W,_ as A}from"./_plugin-vue_export-helper-CdNtBZEX.js";import{p as _,E as H}from"./el-empty-Bn7xiswB.js";import{v as Q}from"./directive-Dm5nZDbv.js";import"./vendor-V8ft6Cc5.js";import"./index-4GYvJih2.js";import{L as z}from"./LoadFailure-BtCS2XEq.js";import{r as G}from"./requestError-DpmqbpGB.js";import{d as Z,k as J,w as K,D as O,c as E,a as p,n as R,t as c,I as k,p as X,G as V,H as P,ae as Y,r as v,b as f,V as ee,a4 as te,ab as ne,o as m}from"./vue-CTtKnO6B.js";import{u as ae}from"./i18n-Cyg80ZX1.js";import{a as se}from"./useUrlState-Bnv8Vefz.js";import{w as ie,r as re}from"./element-icons-DTlruW89.js";import"./SptIcon-gdJIWdZZ.js";const oe={class:"page"},le={class:"head"},ue={class:"title-block"},ce={class:"title"},de={class:"meta"},pe={key:1,class:"frame-shell"},ve=["title","srcdoc"],fe=Z({__name:"PluginView",setup(me){const B=te(),L=ne(),{t:r,locale:ge}=ae(),b=se("tab",""),g=v(null),o=v(""),l=v(""),u=v(!1),y=v(null),s=f(()=>String(B.params.pluginId||"")),h=f(()=>String(B.params.viewId||"")),w=f(()=>{var e,t;return(((t=(e=g.value)==null?void 0:e.contributes)==null?void 0:t.views)||[]).find(n=>n.id===h.value)}),$=f(()=>{var e,t;return((e=w.value)==null?void 0:e.title)||((t=g.value)==null?void 0:t.name)||"Plugin View"}),S=f(()=>r("plugins.viewTitle",{name:$.value}));function I(e){const t=(e||"index.html").replace(/^\/+/,"");return t.startsWith("web/")?t.slice(4):t}function T(e){const n=I(e).split("/").filter(Boolean);if(!n.length)return`/api/v1/plugins/${encodeURIComponent(s.value)}/assets/`;const a=n[n.length-1]||"",C=(/\.[A-Za-z0-9]+$/.test(a)?n.slice(0,-1):n).map(N=>encodeURIComponent(N)).join("/"),F=C?`${C}/`:"";return`/api/v1/plugins/${encodeURIComponent(s.value)}/assets/${F}`}function M(){return`<script>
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
<\/script>`}function x(e,t){const n=/<head[^>]*>/i;return n.test(e)?e.replace(n,a=>`${a}
${t}`):`${t}
${e}`}function U(e,t){const n=`<base href="${t}">`,a=M(),i=/<base\b/i.test(e)?e.replace(/<base\b[^>]*>/i,n):x(e,n);return x(i,a)}async function j(e){var a;if(!((a=y.value)!=null&&a.contentWindow)||e.source!==y.value.contentWindow||e.origin!=="null")return;const t=e.data||{};if(t.ptp!=="plugin-host"||!t.id)return;const n=e.source;try{const i=await _.bridge(s.value,String(t.method||""),t.params||{});n.postMessage({ptp:"plugin-host-result",id:t.id,ok:!0,result:i},e.origin)}catch(i){n.postMessage({ptp:"plugin-host-result",id:t.id,ok:!1,error:i.message||"Bridge failed"},e.origin)}}let d=0;async function q(){const e=++d;u.value=!0;try{const t=await _.get(s.value);if(e!==d)return;if(g.value=t,!w.value){o.value="",l.value=r("apiErr.notFound");return}const[,n]=await Promise.all([_.assetTicket(s.value),_.asset(s.value,I(w.value.path))]);if(e!==d)return;o.value=U(n,T(w.value.path)),l.value=""}catch(t){if(e!==d)return;const n=G(t);l.value=n.userMessage||n.message||r("common.loadFailed")}finally{e===d&&(u.value=!1)}}J(()=>{window.addEventListener("message",j),b.value||(b.value="installed")}),K([s,h],()=>{o.value="",g.value=null,q()},{immediate:!0});function D(){L.push({name:"plugins",query:{tab:b.value}})}return O(()=>window.removeEventListener("message",j)),(e,t)=>{const n=W,a=H,i=Q;return m(),E("div",oe,[p("div",le,[p("div",ue,[R(n,{icon:c(ie),circle:"","aria-label":c(r)("common.back"),onClick:D},null,8,["icon","aria-label"]),p("div",null,[p("h2",ce,k($.value),1),p("div",de,k(s.value)+" / "+k(h.value),1)])]),R(n,{icon:c(re),loading:u.value,onClick:q},{default:X(()=>[ee(k(c(r)("common.refresh")),1)]),_:1},8,["icon","loading"])]),l.value&&!u.value?(m(),V(z,{key:0,title:c(r)("common.loadFailed"),detail:l.value,onRetry:q},null,8,["title","detail"])):P("",!0),o.value||!l.value?Y((m(),E("div",pe,[o.value?(m(),E("iframe",{key:`${s.value}:${h.value}:${o.value.length}`,ref_key:"frame",ref:y,class:"plugin-frame",title:S.value,srcdoc:o.value,sandbox:"allow-scripts allow-forms allow-popups allow-modals",referrerpolicy:"no-referrer"},null,8,ve)):u.value?P("",!0):(m(),V(a,{key:1,description:c(r)("common.noData")},null,8,["description"]))])),[[i,u.value]]):P("",!0)])}}}),je=A(fe,[["__scopeId","data-v-5abeeed5"]]);export{je as default};
