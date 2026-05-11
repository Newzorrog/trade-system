const fs = require('fs');
const c = fs.readFileSync('c:/Users/newzo/CodeBuddy/20260509103916/temp_app.js', 'utf8');

// Find the sidebar/navigation definition with all menu groups
// Look for navigation groups with icon + label patterns
const navGroupPattern = /[>{]icon:(\w+),[^}]*name:"([^"]+)"[^}]*children:\[/g;
let match;
console.log("=== NAV GROUPS WITH CHILDREN ===");
while ((match = navGroupPattern.exec(c)) !== null) {
  const startIdx = match.index;
  // Extract a reasonable chunk after the match
  const chunk = c.substring(startIdx, startIdx + 2000);
  console.log(`\n--- ${match[2]} (icon: ${match[1]}) ---`);
  // Find child items
  const childItems = [...chunk.matchAll(/\{[^{}]*name:"([^"]+)"[^{}]*path:"([^"]+)"[^{}]*\}/g)];
  childItems.forEach(ci => console.log(`  ${ci[2]} -> ${ci[1]}`));
}

// Try another pattern - search for menu definitions with name and path
const menuGroupPattern2 = /\{name:"([^"]+)",icon:\w+,children:\[([^\]]+)\]/g;
console.log("\n=== NAV GROUPS PATTERN2 ===");
while ((match = menuGroupPattern2.exec(c)) !== null) {
  console.log(`\n--- ${match[1]} ---`);
  const children = match[2];
  const childItems = [...children.matchAll(/name:"([^"]+)"[^}]*path:"([^"]+)"/g)];
  childItems.forEach(ci => console.log(`  ${ci[2]} -> ${ci[1]}`));
}

// Try to find the complete sidebar configuration
// Search for the main layout/sidebar definition
const sidebarIdx = c.indexOf('数据仪表盘');
if (sidebarIdx > -1) {
  const chunk = c.substring(Math.max(0, sidebarIdx - 500), sidebarIdx + 5000);
  console.log("\n=== SIDEBAR CHUNK ===");
  console.log(chunk.substring(0, 3000));
}

// Extract all page component names
const componentPatterns = [...c.matchAll(/function\s+(\w+)\s*\(/g)];
const pageComponents = componentPatterns.filter(m => m[1].length > 3).map(m => m[1]);
console.log("\n=== COMPONENT FUNCTIONS (first 50) ===");
console.log([...new Set(pageComponents)].slice(0, 50).join('\n'));
