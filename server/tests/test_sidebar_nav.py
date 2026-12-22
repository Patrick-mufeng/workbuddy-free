"""左侧主导航（sidebar-nav）的分组语义（前端逻辑，借 Node 执行）+ 渲染层结构不变式。

旧的浮动底栏已替换为 workbuddy-free 风格的左侧栏：分组语义、9 个一级目的地、
对话/密钥/模型三节的页内二级导航仍保持不变。本文件锁住这些「做错了不会报错」的
结构约束。
"""
from __future__ import annotations

import json
import re
import shutil
import subprocess
import unittest
from pathlib import Path

_ROOT = Path(__file__).resolve().parents[2]
_WEB = _ROOT / 'web'
_SCRIPT = _WEB / 'lib' / 'sidebar-nav.test.mjs'
_PURE = _WEB / 'lib' / 'sidebar-nav.ts'
_SIDEBAR = _WEB / 'components' / 'common' / 'layout' / 'Sidebar.tsx'
_LOCALES = _WEB / 'lib' / 'i18n' / 'locales'
_NODE = shutil.which('node')
_MIN_MAJOR = 22


def _node_major() -> int | None:
    if not _NODE:
        return None
    try:
        out = subprocess.run([_NODE, '--version'], capture_output=True,
                             text=True, timeout=15).stdout.strip()
        return int(out.lstrip('v').split('.')[0])
    except Exception:  # noqa: BLE001
        return None


_MAJOR = _node_major()


def _code(path: Path) -> str:
    src = path.read_text(encoding='utf-8')
    src = re.sub(r'/\*.*?\*/', '', src, flags=re.S)
    src = re.sub(r'\{/\*.*?\*/\}', '', src, flags=re.S)
    return re.sub(r'//[^\n]*', '', src)


class SidebarNavBehaviourTest(unittest.TestCase):
    """跑 Node 侧的行为测试：分组与路径激活的真实实现。"""

    @unittest.skipUnless(_NODE, '未安装 node，跳过前端逻辑测试')
    @unittest.skipUnless(_MAJOR is not None and _MAJOR >= _MIN_MAJOR,
                         f'需要 node ≥ {_MIN_MAJOR}（type stripping），当前 {_MAJOR}')
    def test_sidebar_nav(self) -> None:
        self.assertTrue(_SCRIPT.is_file(), f'缺少测试脚本: {_SCRIPT}')

        def run_once() -> subprocess.CompletedProcess:
            return subprocess.run(
                [_NODE, '--experimental-strip-types', str(_SCRIPT)],
                capture_output=True, text=True, timeout=120, cwd=str(_ROOT),
            )

        proc = run_once()
        if proc.returncode not in (0, 1):
            proc = run_once()
        out = (proc.stdout or '') + (proc.stderr or '')
        self.assertEqual(proc.returncode, 0, f'侧栏导航逻辑不符合预期：\n{out}')
        self.assertIn('all passed', out, f'脚本没有跑到通过：\n{out}')


class SidebarNavInvariantTest(unittest.TestCase):

    def test_module_stays_runnable_without_node_modules(self) -> None:
        offenders = [
            line.strip() for line in _code(_PURE).splitlines()
            if line.strip().startswith('import ')
            and not line.strip().startswith('import type')
        ]
        self.assertEqual(offenders, [], 'sidebar-nav.ts 出现了运行时 import：\n  '
                         + '\n  '.join(offenders))

    def test_sidebar_uses_the_pure_nav_config(self) -> None:
        code = _code(_SIDEBAR)
        self.assertIn('SIDEBAR_NAV', code)
        self.assertIn('groupSidebarNav', code)
        self.assertIn('isSidebarNavActive', code)
        self.assertIn('data-slot="app-sidebar"', code)
        self.assertIn('data-slot="sidebar-nav-item"', code)
        self.assertIn('AddAccountDialog', code)
        self.assertIn('ProfileDialog', code)
        self.assertIn('workbuddy-free', code)

    def test_brand_and_group_labels_exist_in_all_locales(self) -> None:
        needed = ['brand.subtitle', 'nav.dashboard', 'nav.accounts', 'nav.keys', 'nav.models',
                  'nav.stats', 'nav.logs', 'nav.traces', 'nav.security', 'nav.settings',
                  'nav.groupOverview', 'nav.groupOps', 'nav.groupGovernance',
                  'nav.quickAdd', 'nav.profile']
        missing: list[str] = []
        for path in sorted(_LOCALES.glob('*.json')):
            data = json.loads(path.read_text(encoding='utf-8'))
            for dotted in needed:
                head, _, tail = dotted.partition('.')
                node = data.get(head)
                if not isinstance(node, dict) or not isinstance(node.get(tail), str) \
                        or not node.get(tail).strip():
                    missing.append(f'{path.name}: {dotted}')
        self.assertEqual(missing, [], '语言包缺少侧栏用到的键：\n  ' + '\n  '.join(missing))

    def test_every_nav_destination_has_a_route(self) -> None:
        code = _code(_PURE)
        start = code.index('export const SIDEBAR_NAV')
        block = code[start:code.index('\n];', start)]
        hrefs = re.findall(r"href:\s*'([^']+)'", block)
        self.assertEqual(len(hrefs), 9, f'SIDEBAR_NAV 应当是 9 项：{hrefs}')
        for href in hrefs:
            page = _WEB / 'app' / '(main)' / href.strip('/') / 'page.tsx'
            self.assertTrue(page.is_file(), f'{href} 缺少路由页面：{page.relative_to(_ROOT)}')

    def test_absorbed_pages_stay_out_of_primary_nav(self) -> None:
        code = _code(_PURE)
        start = code.index('export const SIDEBAR_NAV')
        block = code[start:code.index('\n];', start)]
        hrefs = re.findall(r"href:\s*'([^']+)'", block)
        for absorbed in ('/tasks', '/red-packets', '/playground'):
            self.assertNotIn(absorbed, hrefs,
                             f'{absorbed} 应留在页内二级导航，不占一级导航')


if __name__ == '__main__':
    unittest.main()
