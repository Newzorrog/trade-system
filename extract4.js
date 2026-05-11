const fs = require('fs');
const c = fs.readFileSync('c:/Users/newzo/CodeBuddy/20260509103916/temp_app.js', 'utf8');

// Find sidebar data - search for the Chinese menu labels and extract surrounding context
const labels = ['数据仪表盘', '经营决策仪表盘', '业务仪表盘', '风险管控仪表盘', '资金核算仪表盘', 
  '生产管理', '合同管理', '客户管理', '供应商管理', '出口订单', '代理出口', '采购合同',
  '货代协议', '订单跟踪', '垫资管理', '财务收款', '财务付款', '发票管理',
  '结算管理', '退税管理', '物流运输', '报关报检', '审批管理', '系统设置',
  '工厂管理', '代理管理', '商户管理', '货代管理', '海外客户'];

labels.forEach(label => {
  const idx = c.indexOf(label);
  if (idx > -1) {
    const chunk = c.substring(Math.max(0, idx - 100), Math.min(c.length, idx + 300));
    console.log(`\n=== ${label} (at ${idx}) ===`);
    console.log(chunk);
  }
});

// Also find the main navigation array definition
const navArrayIdx = c.indexOf('数据仪表盘');
if (navArrayIdx > -1) {
  // Find the beginning of the array
  let start = navArrayIdx;
  for (let i = navArrayIdx; i > Math.max(0, navArrayIdx - 5000); i--) {
    if (c[i] === '[' && c.substring(i, i+50).includes('icon')) {
      start = i;
      break;
    }
  }
  // Find the end
  let depth = 0;
  let end = start;
  for (let i = start; i < c.length; i++) {
    if (c[i] === '[') depth++;
    if (c[i] === ']') depth--;
    if (depth === 0) { end = i + 1; break; }
  }
  console.log("\n\n=== FULL NAVIGATION ARRAY ===");
  console.log(c.substring(start, Math.min(end, start + 15000)));
}
