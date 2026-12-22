/**
 * `web/lib/sidebar-nav.ts` 的行为测试（Node 直接跑 .ts 源码）。
 *
 *     node --experimental-strip-types web/lib/sidebar-nav.test.mjs
 */
import assert from 'node:assert/strict';
import {SIDEBAR_NAV, groupSidebarNav, isSidebarNavActive} from './sidebar-nav.ts';

let passed = 0;
function test(name, fn) {
  fn();
  passed++;
  console.log('ok -', name);
}

test('导航保留 9 个一级目的地（与旧底栏一致，顺序固定）', () => {
  assert.deepEqual(
    SIDEBAR_NAV.map((i) => i.href),
    ['/dashboard', '/accounts', '/keys', '/models', '/stats', '/logs', '/traces', '/security', '/settings'],
  );
});

test('每项都有 labelKey / icon / groupKey，组名只挂在每组第一项', () => {
  for (const item of SIDEBAR_NAV) {
    assert.ok(item.labelKey, `${item.href} 缺 labelKey`);
    assert.ok(item.icon, `${item.href} 缺 icon`);
    assert.ok(item.groupKey, `${item.href} 缺 groupKey`);
  }
  assert.equal(SIDEBAR_NAV[0].groupLabelKey, 'nav.groupOverview');
  assert.equal(SIDEBAR_NAV[1].groupLabelKey, 'nav.groupOps');
  assert.equal(SIDEBAR_NAV[4].groupLabelKey, 'nav.groupGovernance');
  for (const i of [2, 3, 5, 6, 7, 8]) {
    assert.equal(SIDEBAR_NAV[i].groupLabelKey, undefined);
  }
});

test('分组：总览 1 / 运营 3 / 治理 5', () => {
  const groups = groupSidebarNav();
  assert.deepEqual(groups.map((g) => g.key), ['overview', 'ops', 'governance']);
  assert.deepEqual(groups.map((g) => g.items.length), [1, 3, 5]);
  assert.equal(groups[0].labelKey, 'nav.groupOverview');
  assert.equal(groups[1].labelKey, 'nav.groupOps');
  assert.equal(groups[2].labelKey, 'nav.groupGovernance');
});

test('分组只合并相邻同组项', () => {
  const groups = groupSidebarNav([
    {href: '/a', labelKey: 'x', icon: 'x', groupKey: 'ops'},
    {href: '/b', labelKey: 'y', icon: 'y', groupKey: 'ops'},
    {href: '/c', labelKey: 'z', icon: 'z', groupKey: 'overview'},
    {href: '/d', labelKey: 'w', icon: 'w', groupKey: 'ops'},
  ]);
  assert.equal(groups.length, 3);
  assert.deepEqual(groups.map((g) => g.items.length), [2, 1, 1]);
});

test('路径激活：根路径映射 dashboard，子路由归属对应一级项', () => {
  assert.equal(isSidebarNavActive('/', '/dashboard'), true);
  assert.equal(isSidebarNavActive('/dashboard/', '/dashboard'), true);
  assert.equal(isSidebarNavActive('/settings/upstream', '/settings'), true);
  assert.equal(isSidebarNavActive('/accounts', '/accounts'), true);
  assert.equal(isSidebarNavActive('/tasks', '/accounts'), false);
  assert.equal(isSidebarNavActive('/settings/models', '/models'), false);
  assert.equal(isSidebarNavActive('/models', '/models'), true);
});

test('路径激活支持 basePath', () => {
  assert.equal(isSidebarNavActive('/workbuddy-manager/dashboard', '/dashboard', '/workbuddy-manager'), true);
  assert.equal(isSidebarNavActive('/workbuddy-manager/settings/proxy', '/settings', '/workbuddy-manager'), true);
  assert.equal(isSidebarNavActive('/workbuddy-manager/accounts', '/keys', '/workbuddy-manager'), false);
});

console.log(`\nall passed (${passed})`);
