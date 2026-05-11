const fs = require('fs');
const c = fs.readFileSync('c:/Users/newzo/CodeBuddy/20260509103916/temp_app.js', 'utf8');

// Extract routes
const routes = [...c.matchAll(/path:"([^"]+)"/g)].map(m => m[1]);
console.log("=== ROUTES ===");
console.log([...new Set(routes)].join('\n'));

// Extract labels
const labels = [...c.matchAll(/label:"([^"]+)"/g)].map(m => m[1]);
console.log("\n=== LABELS ===");
console.log([...new Set(labels)].join('\n'));

// Extract roles
const roles = [...c.matchAll(/role:"([^"]+)"/g)].map(m => m[1]);
console.log("\n=== ROLES ===");
console.log([...new Set(roles)].join('\n'));

// Extract icon+label combos (menu items)
const menuItems = [...c.matchAll(/icon:\s*(\w+),\s*label:"([^"]+)"/g)].map(m => `${m[1]}: ${m[2]}`);
console.log("\n=== MENU ITEMS ===");
console.log([...new Set(menuItems)].join('\n'));

// Extract status values
const statuses = [...c.matchAll(/status:"([^"]+)"/g)].map(m => m[1]);
console.log("\n=== STATUSES ===");
console.log([...new Set(statuses)].join('\n'));

// Extract type values
const types = [...c.matchAll(/type:"([^"]+)"/g)].map(m => m[1]);
console.log("\n=== TYPES ===");
console.log([...new Set(types)].slice(0, 50).join('\n'));
