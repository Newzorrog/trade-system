const fs = require('fs');
const c = fs.readFileSync('c:/Users/newzo/CodeBuddy/20260509103916/temp_app.js', 'utf8');

// Extract key UI patterns - look for className patterns to understand styling
// Find all the page components and their main structures

// 1. Find the login page component
const loginPageIdx = c.indexOf('path:"/login"');
if (loginPageIdx > -1) {
  // Go backwards to find the component
  let start = c.lastIndexOf('function', loginPageIdx);
  if (start > -1 && loginPageIdx - start < 5000) {
    const chunk = c.substring(start, start + 3000);
    fs.writeFileSync('c:/Users/newzo/CodeBuddy/20260509103916/login_page.txt', chunk, 'utf8');
    console.log('Written login_page.txt');
  }
}

// 2. Find dashboard page 
const dashboardIdx = c.indexOf('path:"/dashboard"');
if (dashboardIdx > -1) {
  // Find the component that renders dashboard
  const chunk = c.substring(Math.max(0, dashboardIdx - 500), dashboardIdx + 3000);
  fs.writeFileSync('c:/Users/newzo/CodeBuddy/20260509103916/dashboard_page.txt', chunk, 'utf8');
  console.log('Written dashboard_page.txt');
}

// 3. Find the main layout component (sidebar + header)
const sidebarIdx = c.indexOf('工作台');
if (sidebarIdx > -1) {
  const chunk = c.substring(Math.max(0, sidebarIdx - 3000), sidebarIdx + 3000);
  fs.writeFileSync('c:/Users/newzo/CodeBuddy/20260509103916/layout.txt', chunk, 'utf8');
  console.log('Written layout.txt');
}

// 4. Extract all mock data arrays (these define the data structure)
const mockDataArrays = [...c.matchAll(/const\s+\w+\s*=\s*\[\s*\{id:/g)];
console.log('\n=== MOCK DATA ARRAYS ===');
mockDataArrays.forEach(m => {
  const start = m.index;
  const chunk = c.substring(start, start + 200);
  const varName = chunk.match(/const\s+(\w+)/);
  console.log(varName ? varName[1] : 'unknown');
});

// 5. Extract mock user data
const mockUserIdx = c.indexOf('username:"admin"');
if (mockUserIdx > -1) {
  const chunk = c.substring(Math.max(0, mockUserIdx - 1000), mockUserIdx + 2000);
  fs.writeFileSync('c:/Users/newzo/CodeBuddy/20260509103916/mock_users.txt', chunk, 'utf8');
  console.log('Written mock_users.txt');
}

// 6. Extract complete list of all mock/demo data structures
const allMockData = [...c.matchAll(/const\s+\w+\s*=\s*\[/g)];
console.log('\n=== ALL ARRAY DEFINITIONS (count) ===');
console.log(allMockData.length);

// 7. Find the data model structure - look for id, name, status patterns
const dataModelPatterns = [...c.matchAll(/\{id:"([^"]+)",name:"([^"]+)"/g)];
console.log('\n=== DATA MODEL INSTANCES (first 30) ===');
dataModelPatterns.slice(0, 30).forEach(m => console.log(`${m[1]}: ${m[2]}`));
