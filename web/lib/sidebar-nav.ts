/**
 * 左侧主导航清单（纯数据，零运行时依赖）。
 *
 * 与旧版浮动底栏的 9 个目的地保持一致：
 *   总览：仪表盘
 *   运营：账号 / 密钥 / 模型
 *   治理：用量 / 日志 / 轨迹 / 安全 / 设置
 *
 * 被吸收进页内二级导航的页面（tasks / red-packets / playground）不在一级导航里，
 * 继续由 `@/lib/section-nav` 提供入口。命令面板清单 `@/lib/command-palette`
 * 与此处目的地集合必须保持同步（由服务端守卫测试校验）。
 */
export type SidebarNavItem = {
  href: string;
  /** `nav.*` i18n key */
  labelKey: string;
  /** 图标键（由 Sidebar 映射到 lucide 组件） */
  icon: string;
  /** 分组键：相邻同组项归入同一组 */
  groupKey: 'overview' | 'ops' | 'governance';
  /** 只有每组第一项带组名 key */
  groupLabelKey?: string;
};

export const SIDEBAR_GROUP_ORDER = ['overview', 'ops', 'governance'] as const;

export const SIDEBAR_NAV: readonly SidebarNavItem[] = [
  {
    href: '/dashboard',
    labelKey: 'nav.dashboard',
    icon: 'dashboard',
    groupKey: 'overview',
    groupLabelKey: 'nav.groupOverview',
  },
  {
    href: '/accounts',
    labelKey: 'nav.accounts',
    icon: 'accounts',
    groupKey: 'ops',
    groupLabelKey: 'nav.groupOps',
  },
  {
    href: '/keys',
    labelKey: 'nav.keys',
    icon: 'keys',
    groupKey: 'ops',
  },
  {
    href: '/models',
    labelKey: 'nav.models',
    icon: 'models',
    groupKey: 'ops',
  },
  {
    href: '/stats',
    labelKey: 'nav.stats',
    icon: 'stats',
    groupKey: 'governance',
    groupLabelKey: 'nav.groupGovernance',
  },
  {
    href: '/logs',
    labelKey: 'nav.logs',
    icon: 'logs',
    groupKey: 'governance',
  },
  {
    href: '/traces',
    labelKey: 'nav.traces',
    icon: 'traces',
    groupKey: 'governance',
  },
  {
    href: '/security',
    labelKey: 'nav.security',
    icon: 'security',
    groupKey: 'governance',
  },
  {
    href: '/settings',
    labelKey: 'nav.settings',
    icon: 'settings',
    groupKey: 'governance',
  },
];

export type SidebarNavGroup = {
  key: SidebarNavItem['groupKey'];
  labelKey?: string;
  items: readonly SidebarNavItem[];
};

/** 按 `groupKey` 把导航项分组；只保留相邻同组项（顺序与 SIDEBAR_NAV 一致）。 */
export function groupSidebarNav(items: readonly SidebarNavItem[] = SIDEBAR_NAV): SidebarNavGroup[] {
  const groups: SidebarNavGroup[] = [];
  for (const item of items) {
    const last = groups[groups.length - 1];
    if (last && last.key === item.groupKey) {
      last.items = [...last.items, item];
      if (!last.labelKey && item.groupLabelKey) last.labelKey = item.groupLabelKey;
      continue;
    }
    groups.push({
      key: item.groupKey,
      labelKey: item.groupLabelKey,
      items: [item],
    });
  }
  return groups;
}

/** 当前路径是否命中某项导航（含其子路由；settings 下任意 tab 都算 settings）。 */
export function isSidebarNavActive(pathname: string, href: string, basePath = ''): boolean {
  let path = pathname || '/';
  if (basePath && (path === basePath || path.startsWith(`${basePath}/`))) {
    path = path.slice(basePath.length) || '/';
  }
  if (path.length > 1) path = path.replace(/\/+$/, '');
  if (href === '/dashboard') return path === '/' || path === '/dashboard';
  return path === href || path.startsWith(`${href}/`);
}
