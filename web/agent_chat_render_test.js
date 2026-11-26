// 伙伴页结构测试：确认「会话」按钮进了工卡模板，且卡片内部布局与 CSS 一致。
//
// 不执行 renderAgents（它依赖整页 DOM），而是对源码做静态断言。
// 这样测试稳定，也能在改动模板时立刻发现按钮掉出了卡片底部。
const fs = require('node:fs');
const assert = require('node:assert/strict');

const bundle = fs.readFileSync(process.argv[2], 'utf8');

// 1. 工卡模板必须包含会话按钮，并带上伙伴 ID
assert.match(
  bundle,
  /data-agent-chat="\$\{escapeHTML\(a\.id\)\}"/,
  'agent badge template must expose data-agent-chat',
);
assert.match(bundle, /class="agent-chat-btn"/, 'chat button must carry its class');

// 2. 会话按钮落在卡片底部动作条里，不能掉到卡片外
assert.match(bundle, /const foot=`<div class="agent-badge-foot">/, 'badge footer template is missing');
assert.match(bundle, /\$\{foot\}\$\{chat\}/, 'chat button must render inside the badge footer');

// 3. 点击必须接到 startAgentChat
assert.match(
  bundle,
  /\[data-agent-chat\][\s\S]{0,120}startAgentChat\(/,
  'chat button click must call startAgentChat',
);

// 4. 卡片是纵向堆叠的：孔位、身份、字段、序列号、动作条
const order = ['class="agent-badge"', 'agent-badge-slot', 'agent-badge-who', 'agent-badge-fields', 'agent-badge-strip', '${foot}'];
const positions = order.map((token) => bundle.indexOf(token));
positions.forEach((at, i) => {
  assert.ok(at > 0, 'badge card is missing ' + order[i]);
  if (i > 0) assert.ok(at > positions[i - 1], 'badge card must render ' + order[i] + ' after ' + order[i - 1]);
});

// 5. 工卡是双面的：正面身份、背面交付，点卡片翻面
assert.match(bundle, /class="agent-badge-face agent-badge-front"/, 'front face is missing');
assert.match(bundle, /class="agent-badge-face agent-badge-back"/, 'back face is missing');
assert.match(bundle, /agent-badge-back-rows/, 'back face must list outputs and gates');
assert.match(bundle, /data-agent-edit="\$\{escapeHTML\(a\.id\)\}"/, 'back face needs the edit action');
assert.match(
  bundle,
  /function setAgentBadgeFlip\(card,on\)\{[\s\S]{0,400}agent-badge-flipped/,
  'flip helper must toggle the flipped class',
);
assert.match(
  bundle,
  /card\.onclick=e=>\{if\(e\.target\.closest\('button,a'\)\)return;[\s\S]{0,40}\}/,
  'card body click must flip instead of opening the editor',
);

// 5. CSS 里卡片墙按可用宽度自动铺列，卡片本身是纵向 flex
const css = fs.readFileSync(require('node:path').join(__dirname, 'product-v4.css'), 'utf8');
const wall = /#agentsView \.agent-cards\{[^}]*grid-template-columns:([^;]+);/.exec(css);
assert(wall, 'badge wall grid is missing');
assert.match(wall[1], /auto-fill/, 'badge wall should auto-fill columns: ' + wall[1].trim());
assert.match(
  css,
  /#agentsView \.agent-badge-face\{[^}]*flex-direction:column/,
  'badge faces must stack vertically',
);

// 7. 翻面动效必须存在，并尊重减少动效
assert.match(css, /#agentsView \.agent-badge-flipped \.agent-badge-front\{[^}]*rotateY\(90deg\)/, 'front must turn away when flipped');
assert.match(css, /#agentsView \.agent-badge-flipped \.agent-badge-back\{[^}]*rotateY\(0\)/, 'back must turn into view when flipped');
assert.match(css, /#agentsView \.agent-badge:focus-visible \.agent-badge-face/, 'both faces must show the focus ring');
assert.match(css, /prefers-reduced-motion:reduce\)\{[\s\S]{0,200}\.agent-badge-face/, 'flip must respect reduced motion');

// 6. 按钮样式必须存在
assert.match(css, /#agentsView \.agent-chat-btn/, 'chat button style is missing');

console.log('agent chat button structure ok');
