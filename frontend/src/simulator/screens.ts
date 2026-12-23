// محرك شاشات السيميليتور — منقول من النموذج الأولي (prototype/index.html).
// كل شاشة تُرسم كـ HTML/CSS خالص (بدون أي صور PNG/JPG) بشكل جلاسي مودرن،
// والعناصر القابلة للضغط تحمل data-act، وحقول الكتابة data-input-act.
// eslint-disable-next-line @typescript-eslint/no-explicit-any
type Any = any;
import deraahLogo from '../assets/deraah-logo.webp';
const esc=(s:Any)=>String(s??'').replace(/[&<>"]/g,(c:string)=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c] as string));
const POS_BUTTONS=[
 ['pos-qty','تعيين الكمية'],['pos-cancel-row','إلغاء صف'],['pos-coupon','إضافة كوبون'],
 ['pos-hold','تعليق فاتورة'],['pos-recall','استدعاء فاتورة'],['pos-cancel','إلغاء فاتورة'],
 ['pos-return','إرجاع فاتورة'],['pos-apps','توصيل التطبيقات'],['pos-discount','خصم مبلغ'],
 ['pos-cash','نقدي','wide'],['pos-rajhi','راجحي مكافآت'],
 ['pos-network','شبكة'],['pos-qitaf','قطاف','wide'],
 ['pos-tamara','تمارا'],['pos-network-manual','شبكة يدوي','wide'],
 ['pos-tabby','تابي'],['pos-offers','إظهار العروض','wide'],
 ['pos-mukafaati','مكافآتي'],['pos-gift','Resal Gift Card'],['pos-cancel-pay','إلغاء طريقة السداد'],
 ['pos-apple','أبل دايركت'],['pos-madfu','Madfu'],['pos-eft','EFT'],
];
const REPORT_TILES=['المبيعات حسب الموظفين','تقرير المبيعات حسب الساعة','تقرير المبيعات حسب السجل','أهم 10 منتجات','تقرير حركات الإرجاع','تقرير المبيعات حسب الخصم','مبيعات المتجر حسب نوع الدفع','تجاوزات سعر المتجر','تفاصيل بنود المتجر الملغية','المبيعات المسترجعة حسب فريق العمل','ملخص اليوم','حالة تنزيل مزامنة البيانات','حالة تحميل مزامنة البيانات','دفاتر اليومية الإلكتروني (السويد)','المبيعات حسب مندوب المبيعات'];
const HOME_TILES_TASKS=[['tile-count','جرد الصندوق'],['tile-custody','تسجيل العهدة'],['tile-close','اغلاق الوردية'],['tile-reports','View reports'],['tile-pass','تغيير كلمة المرور'],['tile-mgr','روابط مهام من الادارة'],['tile-hw','Select hardware station'],['tile-x','X Report'],['tile-z','Z Report']];
const HOME_TILES_START=[['tile-price','💰','التحقق من السعر'],['tile-stock','📦','بحث المخزون'],['tile-transfer','📝','التحويلات الصادرة والوارده','w2'],['tile-invoices','🧾','الفواتير والحركات'],['tile-rep2','📊','تقارير'],['tile-outbound','','Outbound operations'],['tile-inbound','','Inbound operations']];

function appbar(title:Any,searchVal?:Any,searchAct?:Any){
  const d=new Date();
  return `<div class="appbar">
    <div class="ws">WS</div>
    <div class="who"><div>المشغّل</div><div>DOSPS1-102 - 224</div></div>
    <div class="who"><div>${d.toLocaleTimeString('en-US',{hour:'numeric',minute:'2-digit'})}</div><div>${d.toLocaleDateString('en-GB')}</div></div>
    <span>؟</span><span>⚙</span><span>🌐</span><span>💬</span>
    ${searchAct?`<input class="search" data-input-act="${searchAct}" placeholder="Search 🔍" value="${esc(searchVal||'')}" style="border:0;font-family:inherit">`:`<div class="search">${esc(searchVal||'Search 🔍')}</div>`}
    <div class="page">${esc(title||'')}</div><span>☰</span></div>
  <div class="rail"><span>⌂</span><span>🛒</span><span>☰</span><span>👜</span><span>0</span></div>`;
}
const miniLogo=`<div class="miniLogo"><img class="realLogo" src="${deraahLogo}" alt="درعه"></div>`;
function labelsHTML(labels:Any){return labels&&labels.length?`<div class="labels">${labels.map((l:Any)=>`<span>${esc(l)}</span>`).join('')}</div>`:'';}

function signinHTML(st:Any){
  return `<section class="screen act"><div class="hamb">☰</div>
  <div class="logoBox"><img class="realLogo" src="${deraahLogo}" alt="درعه DERAAH"></div>
  <div class="signin"><h2>Sign in</h2>
    <label>Store / Register</label>
    <div class="store" dir="rtl">مغلق 102 درعه للعود العثيم مول خريص - الرياض / DOSPS1-102</div>
    <label>Operator ID</label><input data-input-act="operator" autocomplete="off">
    <label>Password</label><input data-input-act="password" type="password" autocomplete="off">
    <button class="signinBtn ready" data-act="signin">Sign in</button></div>
  ${st.panel?`<div class="panel"><h3>الوردية ليست مفتوحة</h3><p>ماذا تريد أن تفعل؟</p>
    <button data-act="openShift">فتح وردية جديدة</button>
    <button data-act="nonDrawer">تنفيذ عملية غير مرتبطة بالدرج</button>
    <button class="cancel" data-act="cancelShift">إلغاء</button></div>`:''}
  </section>`;
}
function homeHTML(st:Any){
  return `<section class="screen act">${appbar('')}${labelsHTML(st.labels)}
  <div class="homeGrid">
    <div class="grp grpTasks"><h4>Tasks</h4><div class="tiles">
      ${HOME_TILES_TASKS.map(([a,l])=>`<button class="tile" data-act="${a}">${l}</button>`).join('')}
    </div></div>
    <div class="grp grpStart"><h4>Get Started</h4><div class="tiles">
      ${HOME_TILES_START.map(([a,ic,l,w])=>`<button class="tile ${w||''}" data-act="${a}">${ic?`<span class="ic">${ic}</span>`:''}${l}</button>`).join('')}
    </div></div>
  </div>${miniLogo}</section>`;
}
function keypadHTML(alpha:Any){
  const keys=[['back','⌫'],['9','9'],['8','8'],['7','7'],['sign','±'],['6','6'],['5','5'],['4','4']];
  const keys2=[['3','3'],['2','2'],['1','1'],['.','.'],['0','0'],['00','00']];
  return `<div class="keys">
    ${keys.map(([k,l])=>`<button data-key="${k}">${l}</button>`).join('')}
    <button class="enter" data-act="amountEnter">⏎</button>
    ${keys2.map(([k,l])=>`<button data-key="${k}">${l}</button>`).join('')}
    ${alpha?'<button data-key="abc">abc</button>':''}
  </div>`;
}
function amountHTML(st:Any){
  return `<section class="screen act">${appbar(st.title||'إعلان مبلغ البدء')}
  <div class="amount"><div class="lbl">${esc(st.dueLabel||'المبلغ')}</div>
    <div class="val">${esc(st.due||'0.00')}</div>
    <div class="cur">العملة<br>SAR</div>
    <div class="cur" style="margin-top:12px">ملاحظات</div><textarea readonly></textarea></div>
  <div class="keypad"><div class="khead"><span class="t">${esc(st.field||'إدخال المبلغ')}</span><span class="v" id="kpVal">0.00</span></div>
    ${keypadHTML(st.alpha)}</div>${miniLogo}</section>`;
}
function posHTML(st:Any){
  const items=st.items||[];
  const rows=items.length?items.map((it:Any)=>`<tr class="${it.selected?'sel':''}"><td>${esc(it.name)}<br><small>${esc(it.code||'')}</small></td><td>${esc(it.qty??1)}</td><td>${esc(it.orig||'')}</td><td>${esc(it.tax||'')}</td><td>${esc(it.total||'')}</td></tr>`).join('')
    :`<tr><td colspan="5" style="text-align:center;color:#888;padding:26px">لا توجد بنود بعد</td></tr>`;
  const totals=st.totals?`<div class="totals">${Object.entries(st.totals).map(([k,v])=>`<div class="${k.includes('مستحق')?'due':''}"><span>${esc(k)}</span><span>${esc(v)}</span></div>`).join('')}</div>`:'';
  return `<section class="screen act">${appbar(st.title||'الحركة',st.searchVal,'pos-search')}
  <div class="posLayout"><div class="posMain">
    <div class="posTabs"><button class="on" data-act="tab-items">البنود</button><button data-act="tab-payments">المدفوعات</button></div>
    ${st.payments?`<table class="itemsTbl"><tr><th>طريقة الدفع</th><th>المبلغ</th></tr>${st.payments.map((p:Any)=>`<tr class="${p.selected?'sel':''}"><td>${esc(p[0])}</td><td>${esc(p[1])}</td></tr>`).join('')}</table>`
    :`<table class="itemsTbl"><tr><th>المنتج</th><th>الكمية</th><th>السعر الأصلي</th><th>مبلغ الضريبة</th><th>الإجمالي مضافًا إليه الضريبة</th></tr>${rows}</table>`}
    ${st.expand?`<div class="expandLine">${esc(st.expand)}</div>`:''}
    ${totals}
    <div class="custBox">${st.customer?`<span>👤 العميل: <b>${esc(st.customer)}</b> ${esc(st.customerCode||'')}</span>`:`<span>إضافة عميل إلى هذه الحركة</span><button class="btn" data-act="add-customer">إضافة عميل</button>`}
    ${st.rep?`<span>🧑‍💼 مندوب المبيعات: <b>${esc(st.rep)}</b></span>`:`<button class="btn plain" data-act="add-rep">إضافة مندوب</button>`}</div>
  </div>
  <div class="posGrid">${POS_BUTTONS.map(([a,l,w])=>`<button class="${w||''}" data-act="${a}">${l}</button>`).join('')}</div>
  </div></section>`;
}
function dialogHTML(st:Any){
  const bg=st.bg==='pos'?posHTML(st.posState||{}):st.bg==='signin'?signinHTML({}):homeHTML({});
  let inner=`<h3>${esc(st.title||'')}</h3>`;
  if(st.text)inner+=`<p>${esc(st.text)}</p>`;
  if(st.search!==undefined)inner+=`<input class="fld" data-input-act="dialog-search" placeholder="${esc(st.search)}" style="margin-bottom:12px">`;
  (st.list||[]).forEach((it:Any)=>{inner+=`<button class="listBtn" data-act="${it.act}"><span>${esc(it.label)}</span><small>${esc(it.sub||'')}</small></button>`;});
  (st.fields||[]).forEach((f:Any)=>{inner+=`<label>${esc(f.label)}</label><input class="fld" data-input-act="${f.act}" type="${f.type||'text'}" value="${esc(f.value||'')}" ${f.select?'readonly data-act="'+f.act+'"':''}>`;});
  (st.toggles||[]).forEach((t:Any)=>{inner+=`<div class="tglRow"><span>${esc(t.label)}</span><button class="tgl ${t.on?'on':''}" data-act="${t.act}" aria-label="${esc(t.label)}"></button></div>`;});
  if(st.keypad)inner+=`<div class="kpWrap"><div class="kpVal" id="kpVal">0.00</div>${keypadHTML(st.alpha)}</div>`;
  (st.buttons||[]).forEach((b:Any)=>{inner+=`<button class="btn ${b.primary?'':'plain'}" data-act="${b.act}" style="margin-top:10px">${esc(b.label)}</button>`;});
  return bg.replace('</section>',`<div class="dialogOverlay"><div class="dialogCard glass">${inner}</div></div></section>`);
}
function formHTML(st:Any){
  return `<section class="screen act">${appbar(st.title||'')}
  <div class="centerCard glass"><h3>${esc(st.title||'')}</h3>
  ${(st.fields||[]).map((f:Any)=>`<label>${esc(f.label)}</label><input class="fld" data-input-act="${f.act}" type="${f.type||'text'}" value="${esc(f.value||'')}" ${f.select?'readonly data-act="'+f.act+'"':''}>`).join('')}
  <div class="rowBtns">${(st.buttons||[]).map((b:Any)=>`<button class="btn ${b.primary?'':'plain'}" data-act="${b.act}">${esc(b.label)}</button>`).join('')}</div>
  </div>${miniLogo}</section>`;
}
function tableHTML(st:Any){
  const tabs=st.tabs?`<div class="tblTabs">${st.tabs.map((t:Any,i:number)=>`<button class="${i===(st.activeTab||0)?'on':''}" data-act="tab-${i}">${esc(t)}</button>`).join('')}</div>`:'';
  const rows=(st.rows||[]).map((r:Any)=>`<tr class="${r.selected?'sel':''}" ${r.act?`data-act="${r.act}"`:''}>${r.check!==undefined?`<td><span class="chk ${r.check?'on':''}" data-chk="${r.act}">${r.check?'✓':''}</span></td>`:''}${r.cells.map((c:Any)=>`<td>${esc(c)}</td>`).join('')}</tr>`).join('');
  return `<section class="screen act">${appbar(st.title||'',st.searchVal,st.searchAct)}
  <div class="tblWrap"><h3>${esc(st.title||'')}</h3>${tabs}
  <table class="tbl"><tr>${(st.rows&&st.rows[0]&&st.rows[0].check!==undefined)?'<th></th>':''}${(st.cols||[]).map((c:Any)=>`<th>${esc(c)}</th>`).join('')}</tr>${rows}</table>
  ${st.side?`<div class="tblSide">${esc(st.side)}</div>`:''}
  ${st.footer?`<div class="tblFoot">${st.footer.map((b:Any)=>`<button class="btn ${b.primary?'':'plain'}" data-act="${b.act}">${esc(b.label)}</button>`).join('')}</div>`:''}
  </div>${miniLogo}</section>`;
}
function detailHTML(st:Any){
  return `<section class="screen act">${appbar(st.title||'')}
  <div class="centerCard glass"><h3>${esc(st.title||'')}</h3>
  ${st.name?`<div style="font-size:clamp(16px,1.8vw,23px);font-weight:700">${esc(st.name)}</div>`:''}
  ${st.code?`<div style="color:#666;direction:ltr;text-align:right">${esc(st.code)}</div>`:''}
  ${st.price?`<div class="detailPrice">${esc(st.price)}</div>`:''}
  ${st.lines?`<div class="detailLines">${esc(st.lines)}</div>`:''}
  ${st.fields?`<div class="kv">${st.fields.map((f:Any)=>`<b>${esc(f.k)}</b><span>${esc(f.v)}</span>`).join('')}</div>`:''}
  ${st.buttons?`<div class="rowBtns">${st.buttons.map((b:Any)=>`<button class="btn ${b.primary?'':'plain'}" data-act="${b.act}">${esc(b.label)}</button>`).join('')}</div>`:''}
  </div>${miniLogo}</section>`;
}
function reportsHTML(st:Any){
  return `<section class="screen act">${appbar('عرض التقارير')}${labelsHTML(st.labels)}
  <div class="repWrap"><h3>التقارير</h3><div class="repGrid">
  ${REPORT_TILES.map((l:Any,i:number)=>`<button data-act="rep-${i}">${l}</button>`).join('')}
  </div></div>${miniLogo}</section>`;
}
function quizHTML(st:Any){
  return `<section class="screen act">${appbar('اختبر فهمك')}
  <div class="centerCard glass"><h3>❓ ${esc(st.q||'')}</h3>
  ${(st.options||[]).map((o:Any,i:number)=>`<button class="quizOpt" data-act="quiz-${i}">${esc(o)}</button>`).join('')}
  </div>${miniLogo}</section>`;
}
const RENDERERS={signin:signinHTML,home:homeHTML,amount:amountHTML,pos:posHTML,dialog:dialogHTML,keypadDialog:(st:Any)=>dialogHTML({...st,keypad:true}),form:formHTML,table:tableHTML,detail:detailHTML,reports:reportsHTML,quiz:quizHTML};
export { RENDERERS };
