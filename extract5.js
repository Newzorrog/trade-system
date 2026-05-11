const fs = require('fs');
const c = fs.readFileSync('c:/Users/newzo/CodeBuddy/20260509103916/temp_app.js', 'utf8');

// Find sidebar/navigation area around "数据仪表盘" 
const idx = c.indexOf('\u6570\u636e\u4eea\u8868\u76d8');
if (idx > -1) {
  // Extract 3000 chars around it
  const chunk = c.substring(Math.max(0, idx - 500), idx + 3000);
  fs.writeFileSync('c:/Users/newzo/CodeBuddy/20260509103916/nav_chunk.txt', chunk, 'utf8');
  console.log('Written nav_chunk.txt, length: ' + chunk.length);
}

// Find route definitions area - look for the main Routes component
const routeIdx = c.indexOf('path:"/dashboard"');
if (routeIdx > -1) {
  const chunk = c.substring(Math.max(0, routeIdx - 2000), routeIdx + 5000);
  fs.writeFileSync('c:/Users/newzo/CodeBuddy/20260509103916/route_chunk.txt', chunk, 'utf8');
  console.log('Written route_chunk.txt');
}

// Find login page
const loginIdx = c.indexOf('path:"/login"');
if (loginIdx > -1) {
  const chunk = c.substring(Math.max(0, loginIdx - 1000), loginIdx + 2000);
  fs.writeFileSync('c:/Users/newzo/CodeBuddy/20260509103916/login_chunk.txt', chunk, 'utf8');
  console.log('Written login_chunk.txt');
}
