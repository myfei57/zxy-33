package console

// IndexPage renders the farm overview dashboard.
func (s *Server) IndexPage() string {
	return pageLayout("FarmCtl 总览", `
<h2>园区总览</h2>
<div class="card">
<p>大棚、环境、采收与审计四个控制台从这里进入。数据全部以 JSON 文件持久化在本地数据目录。</p>
<p class="muted">接口：/api/overview 返回园区树与读数、批次统计。</p>
</div>
<div class="card">
<table>
<thead><tr><th>园区</th><th>分区</th><th>大棚</th></tr></thead>
<tbody id="tree"></tbody>
</table>
</div>
<script>
fetch('/api/overview').then(r=>r.json()).then(data=>{
  const t=document.getElementById('tree');
  for(const tree of data.tree){
    for(const zone of tree.zones){
      const row=document.createElement('tr');
      row.innerHTML='<td>'+tree.park.name+'</td><td>'+zone.name+'</td><td>'+zone.greenhouses.length+'</td>';
      t.appendChild(row);
    }
  }
});
</script>`)
}

// GreenhousesPage renders the greenhouse state console.
func (s *Server) GreenhousesPage() string {
	return pageLayout("大棚控制台", `
<h2>大棚控制台</h2>
<div class="card">
<table>
<thead><tr><th>名称</th><th>型号</th><th>园区</th><th>分区</th><th>状态</th><th>面积(m²)</th><th>传感器</th></tr></thead>
<tbody id="gh"></tbody>
</table>
</div>
<div class="card">
<h3>切换大棚状态</h3>
<input id="ghId" placeholder="大棚 ID">
<select id="state"><option value="auto">自动</option><option value="manual">手动</option><option value="maintenance">维护</option></select>
<button onclick="changeState()">提交</button>
</div>
<script>
function load(){fetch('/api/greenhouses').then(r=>r.json()).then(list=>{
  const t=document.getElementById('gh');t.innerHTML='';
  for(const g of list){
    const row=document.createElement('tr');
    row.innerHTML='<td>'+g.name+'</td><td>'+g.model+'</td><td>'+g.park+'</td><td>'+g.zone+'</td><td>'+g.state+'</td><td>'+g.capacity_sqm+'</td><td>'+g.sensor_count+'</td>';
    t.appendChild(row);
  }
});}
function changeState(){
  fetch('/api/greenhouses/'+document.getElementById('ghId').value+'/state',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({state:document.getElementById('state').value})}).then(load);
}
load();
</script>`)
}

// ClimatePage renders the environment readings console.
func (s *Server) ClimatePage(gh string) string {
	return pageLayout("环境控制台", `
<h2>环境控制台</h2>
<div class="card">
<input id="gh" placeholder="大棚 ID" value="`+gh+`">
<button onclick="load()">查询</button>
<table>
<thead><tr><th>序号</th><th>温度(°C)</th><th>湿度(%)</th><th>光照(lux)</th><th>土壤湿度(%)</th><th>采集时间</th></tr></thead>
<tbody id="readings"></tbody>
</table>
</div>
<div class="card">
<h3>写入一条读数</h3>
<input id="temp" placeholder="温度">
<input id="hum" placeholder="湿度">
<input id="lux" placeholder="光照">
<input id="moist" placeholder="土壤湿度">
<button onclick="sample()">采集</button>
</div>
<script>
function load(){
  const gh=document.getElementById('gh').value;
  fetch('/api/climate/readings?gh='+gh).then(r=>r.json()).then(list=>{
    const t=document.getElementById('readings');t.innerHTML='';
    for(const r of list){
      const row=document.createElement('tr');
      row.innerHTML='<td>'+r.seq+'</td><td>'+r.temp_c+'</td><td>'+r.humidity+'</td><td>'+r.light_lux+'</td><td>'+r.soil_moisture+'</td><td>'+r.collected_at+'</td>';
      t.appendChild(row);
    }
  });
}
function sample(){
  fetch('/api/climate/sample',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
    greenhouse_id:document.getElementById('gh').value,
    temp_c:parseFloat(document.getElementById('temp').value),
    humidity:parseFloat(document.getElementById('hum').value),
    light_lux:parseFloat(document.getElementById('lux').value),
    soil_moisture:parseFloat(document.getElementById('moist').value)
  })}).then(load);
}
load();
</script>`)
}

// HarvestPage renders the harvest batch console.
func (s *Server) HarvestPage() string {
	return pageLayout("采收控制台", `
<h2>采收控制台</h2>
<div class="card">
<input id="gh" placeholder="大棚 ID">
<button onclick="load()">查询</button>
<table>
<thead><tr><th>批次</th><th>作物</th><th>品种</th><th>重量(kg)</th><th>采收时间</th><th>入库</th></tr></thead>
<tbody id="batches"></tbody>
</table>
</div>
<div class="card">
<h3>登记采收批次</h3>
<input id="crop" placeholder="作物">
<input id="variety" placeholder="品种">
<input id="weight" placeholder="重量">
<button onclick="store()">入库</button>
</div>
<script>
function load(){
  const gh=document.getElementById('gh').value;
  fetch('/api/harvest/batches?gh='+gh).then(r=>r.json()).then(list=>{
    const t=document.getElementById('batches');t.innerHTML='';
    for(const b of list){
      const row=document.createElement('tr');
      row.innerHTML='<td>'+b.id+'</td><td>'+b.crop+'</td><td>'+b.variety+'</td><td>'+b.weight_kg+'</td><td>'+b.picked_at+'</td><td>'+b.stored+'</td>';
      t.appendChild(row);
    }
  });
}
function store(){
  fetch('/api/harvest/batches',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
    greenhouse_id:document.getElementById('gh').value,
    crop:document.getElementById('crop').value,
    variety:document.getElementById('variety').value,
    weight_kg:parseFloat(document.getElementById('weight').value),
    picked_at:new Date().toISOString()
  })}).then(load);
}
load();
</script>`)
}

// AuditPage renders the audit trail console.
func (s *Server) AuditPage(gh string) string {
	return pageLayout("审计控制台", `
<h2>审计控制台</h2>
<div class="card">
<input id="gh" placeholder="大棚 ID" value="`+gh+`">
<button onclick="load()">查询</button>
<table>
<thead><tr><th>时间</th><th>类型</th><th>实体</th><th>大棚</th><th>结果</th><th>说明</th></tr></thead>
<tbody id="events"></tbody>
</table>
</div>
<script>
function load(){
  const gh=document.getElementById('gh').value;
  fetch('/api/audit/events?gh='+gh).then(r=>r.json()).then(list=>{
    const t=document.getElementById('events');t.innerHTML='';
    for(const ev of list){
      const row=document.createElement('tr');
      row.innerHTML='<td>'+ev.at+'</td><td>'+ev.type+'</td><td>'+ev.entity_id+'</td><td>'+ev.greenhouse_id+'</td><td>'+ev.success+'</td><td>'+ev.message+'</td>';
      t.appendChild(row);
    }
  });
}
load();
</script>`)
}
