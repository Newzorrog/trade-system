const fs = require('fs');
const c = fs.readFileSync('c:/Users/newzo/CodeBuddy/20260509103916/temp_app.js', 'utf8');

// Extract sidebar/nav menu structure - look for patterns like {icon:X,label:"Y",path:"Z"}
const menuPatterns = [...c.matchAll(/\{icon:(\w+),label:"([^"]+)",path:"([^"]+)"[^}]*\}/g)];
console.log("=== MENU STRUCTURE ===");
menuPatterns.forEach(m => console.log(`${m[3]} -> ${m[2]} (icon: ${m[1]})`));

// Extract sub-menu patterns
const subMenuPatterns = [...c.matchAll(/\{label:"([^"]+)",path:"([^"]+)"[^}]*\}/g)];
console.log("\n=== SUB-MENU ITEMS ===");
subMenuPatterns.forEach(m => console.log(`${m[2]} -> ${m[1]}`));

// Extract login related
const loginPatterns = [...c.matchAll(/login|password|username|auth|token|session/gi)];
console.log("\n=== AUTH KEYWORDS COUNT ===");
console.log(loginPatterns.length);

// Extract user types / role definitions
const userTypePatterns = [...c.matchAll(/userType|userType:"([^"]+)"|role:"([^"]+)"/g)];
console.log("\n=== USER TYPES ===");
const userTypes = new Set();
userTypePatterns.forEach(m => {
  if (m[1]) userTypes.add(m[1]);
  if (m[2]) userTypes.add(m[2]);
});
console.log([...userTypes].join('\n'));

// Look for mock/demo users
const userPatterns = [...c.matchAll(/\{[^}]*username:"([^"]+)"[^}]*\}/g)];
console.log("\n=== DEMO USERS ===");
userPatterns.forEach(m => console.log(m[1]));

// Look for mock/demo passwords
const passwordPatterns = [...c.matchAll(/password:"([^"]+)"/g)];
console.log("\n=== PASSWORDS ===");
passwordPatterns.forEach(m => console.log(m[1]));
