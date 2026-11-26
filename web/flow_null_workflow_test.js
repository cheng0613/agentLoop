// 画布、属性面板和编辑器都假设 state.workflow 带 nodes；没有可见 SOP 时
// （切到空项目、删掉最后一条 SOP）旧代码会抛出
// "can't access property nodes, state.workflow is null"，用户只看到报错。
// 这里用 state.workflow = null 把这些函数跑一遍，只验证不抛异常。
const fs = require('node:fs');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const bundle = fs.readFileSync(process.argv[2], 'utf8');

function extract(name) {
  const marker = 'function ' + name + '(';
  const start = bundle.indexOf(marker);
  assert(start >= 0, marker);
  const after = bundle.slice(start + marker.length);
  const end = /\n\}\n/.exec(after);
  assert(end, marker + ' body');
  return marker.slice(0, -1) + '(' + after.slice(0, end.index + 2);
}

const noop = () => {};
const fakeEl = () => ({
  innerHTML: '', value: '', textContent: '', hidden: false, open: false,
  dataset: {}, style: {},
  classList: {add: noop, remove: noop, toggle: noop, contains: () => false},
  querySelector: () => null, querySelectorAll: () => [], appendChild: noop,
  setAttribute: noop, addEventListener: noop, focus: noop, remove: noop,
});
const nodesEl = fakeEl(), drawerEl = fakeEl(), selectEl = fakeEl();
const elements = {'#nodes': nodesEl, '#properties': drawerEl, '#canvasEmpty': null};
// 未知选择器也返回可写元素：这里只验证「不抛异常」，不是渲染快照。
const elementFor = sel => elements[sel] ?? (sel === '#canvasEmpty' ? null : fakeEl());

const context = {
  console,
  state: {
    workflow: null, workflowSaved: null, workflowDirty: false,
    selectedNode: null, connectFrom: null, data: {sandboxes: [], workflows: [], agents: []},
    activeRun: null, flowFolds: {},
  },
  toast: noop,
  $: sel => elementFor(sel),
  $$: () => [],
  flowNodeMetrics: {cache: new Map()},
  renderEdges: noop,
  flowViewport: {afterRender: noop},
  flowReadOnly: () => false,
  flowPalette: {render: noop, paint: noop, icon: () => ''},
  renderFlowHeader: noop,
  catalogWorkflows: () => [],
  catalogGeneric: () => false,
  catalogVisible: () => false,
  catalogForeign: () => false,
  isPlatformAdmin: () => false,
  normalizeWorkflowNotifications: noop,
  mountNotificationEditor: noop,
  isPreviewBuildNode: () => false,
  syncPreviewBuildGraph: noop,
  setFlowDrawer: noop,
  ensureNodeDefaults: noop,
  closeNodeDrawer: noop,
  renderPreviewBuildProperties: noop,
  workflowPreviewModel: () => '',
  escapeHTML: v => String(v ?? ''),
  dirty: noop,
  markWorkflowClean: noop,
  rememberOpenWorkflow: noop,
  localStorage: {getItem: () => null, setItem: noop},
  document: {activeElement: null},
};
vm.createContext(context);
for (const name of ['renderWorkflowMeta', 'renderCanvas', 'renderProperties', 'flowDiagnostics', 'bindFlowNode']) {
  vm.runInContext(extract(name), context);
}

// 没选中流程：三个渲染入口都必须走空态，而不是抛 TypeError。
context.renderWorkflowMeta();
context.renderCanvas();
context.renderProperties();
assert.deepEqual(JSON.parse(JSON.stringify(context.flowDiagnostics())), []);
assert.equal(selectEl.value, '', 'workflow select must not be written when nothing is open');
assert.equal(nodesEl.innerHTML, '', 'canvas must be cleared when no workflow is open');
context.bindFlowNode(fakeEl()); // 拖拽中的节点找不到所属流程时直接返回
