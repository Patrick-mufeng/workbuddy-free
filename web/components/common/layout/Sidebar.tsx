'use client';

import {useEffect, useState} from 'react';
import Link from 'next/link';
import {usePathname} from 'next/navigation';
import {
  BarChart3,
  Boxes,
  KeyRound,
  Plus,
  Radar,
  ScrollText,
  Settings,
  ShieldCheck,
  TrendingUp,
  Users,
  User as UserIcon,
} from 'lucide-react';

import {Button} from '@/components/ui/button';
import {Avatar, AvatarFallback} from '@/components/ui/avatar';
import {AddAccountDialog} from '@/components/common/accounts/AddAccountDialog';
import {ProfileDialog} from '@/components/common/layout/ProfileDialog';
import {BrandMark} from '@/components/common/layout/BrandMark';
import {BASE_PATH} from '@/lib/base-path';
import {useAuth} from '@/lib/auth-context';
import {accountApi, systemApi} from '@/lib/api';
import {useT} from '@/lib/i18n/provider';
import {notify} from '@/lib/toast';
import {SIDEBAR_NAV, groupSidebarNav, isSidebarNavActive} from '@/lib/sidebar-nav';
import {cn} from '@/lib/utils';

const ICONS: Record<string, typeof BarChart3> = {
  dashboard: BarChart3,
  accounts: Users,
  keys: KeyRound,
  models: Boxes,
  stats: TrendingUp,
  logs: ScrollText,
  traces: Radar,
  security: ShieldCheck,
  settings: Settings,
};

export function Sidebar() {
  const pathname = usePathname() || '/';
  const {me, isAdmin} = useAuth();
  const t = useT();

  const [addOpen, setAddOpen] = useState(false);
  const [profileOpen, setProfileOpen] = useState(false);
  const [accountCount, setAccountCount] = useState<number | null>(null);
  const [runtimeVersion, setRuntimeVersion] = useState<string | null>(null);
  const [mounted, setMounted] = useState(false);

  const groups = groupSidebarNav(SIDEBAR_NAV);

  useEffect(() => {
    setMounted(true);
  }, []);

  // 真实运行版本（后端为准）。
  useEffect(() => {
    let alive = true;
    systemApi
      .versions()
      .then((v) => {
        if (alive && v?.manager) setRuntimeVersion(v.manager);
      })
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, []);

  // 受管账号数量；账号页增删后通过自定义事件刷新。
  useEffect(() => {
    let alive = true;
    const fetchCount = async () => {
      try {
        const data = await accountApi.list();
        if (alive) setAccountCount(data.total);
      } catch {
        if (alive) setAccountCount(null);
      }
    };
    fetchCount();
    window.addEventListener('workbuddy-manager:accounts-changed', fetchCount);
    return () => {
      alive = false;
      window.removeEventListener('workbuddy-manager:accounts-changed', fetchCount);
    };
  }, []);

  // 每个浏览器会话检测一次新版本。
  useEffect(() => {
    if (!mounted || typeof window === 'undefined') return;
    const KEY = 'workbuddy-manager:update-notified';
    if (window.sessionStorage.getItem(KEY) === '1') return;
    window.sessionStorage.setItem(KEY, '1');

    (async () => {
      try {
        const c = await systemApi.checkUpdate();
        if (!c.has_any) return;
        const parts: string[] = [];
        if (c.manager.has_update) parts.push(t('update.managerVersion', {v: c.manager.latest}));
        if (c.upstream.has_update) parts.push(t('update.upstreamVersion', {v: c.upstream.latest}));
        notify.warn(t('update.newVersion'), t('update.notice', {targets: parts.join(' · ')}));
      } catch {
        /* 检测失败静默 */
      }
    })();
  }, [mounted, t]);

  useEffect(() => {
    const openAdd = () => {
      setProfileOpen(false);
      setAddOpen(true);
    };
    window.addEventListener('workbuddy-manager:open-add-account', openAdd);
    return () => window.removeEventListener('workbuddy-manager:open-add-account', openAdd);
  }, []);

  return (
    <>
      <aside data-slot="app-sidebar" className="wb-sidebar">
        <div data-slot="brand" className="flex items-center gap-2.5 px-2">
          <BrandMark />
          <div className="wb-brand-text min-w-0">
            <div className="truncate text-[16.5px] font-bold leading-tight tracking-[-0.01em]">
              workbuddy-free
            </div>
            <div className="mt-px truncate text-xs text-muted-foreground">
              {t('brand.subtitle')}
            </div>
          </div>
        </div>

        <nav
          data-slot="sidebar-nav"
          aria-label={t('nav.sectionTabs')}
          className="wb-sidebar-nav mt-6 min-h-0 flex-1 overflow-y-auto"
        >
          {groups.map((group) => {
            const items = group.items.map((item) => {
              const Icon = ICONS[item.icon] || BarChart3;
              const active = isSidebarNavActive(pathname, item.href, BASE_PATH);
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  data-slot="sidebar-nav-item"
                  data-active={active ? 'true' : 'false'}
                  aria-current={active ? 'page' : undefined}
                  className="wb-nav-link"
                >
                  <Icon className="h-[18px] w-[18px] shrink-0" strokeWidth={1.6} />
                  <span className="wb-nav-label truncate">{t(item.labelKey)}</span>
                </Link>
              );
            });
            return (
              <div
                key={group.key}
                data-slot="sidebar-group"
                data-group={group.key}
                className="wb-sidebar-group mt-5 first:mt-0"
              >
                {group.labelKey && (
                  <div className="wb-nav-group-label">{t(group.labelKey)}</div>
                )}
                {items}
              </div>
            );
          })}
        </nav>

        <div className="wb-sidebar-foot mt-3 space-y-2">
          <div
            data-slot="sidebar-status"
            className="wb-sidebar-foot-text flex items-center gap-2.5 rounded-xl bg-muted px-3 py-2.5"
          >
            <span className="h-2.5 w-2.5 shrink-0 rounded-full bg-[var(--ok)] shadow-[0_0_0_4px_var(--ok-soft)]" />
            <div className="min-w-0">
              <div className="truncate text-[13px] font-semibold leading-tight">
                {accountCount === null ? '—' : accountCount} · {t('profile.managedAccounts')}
              </div>
              <div className="mt-0.5 truncate text-[11px] text-muted-foreground">
                v{runtimeVersion || '—'}
              </div>
            </div>
          </div>

          {isAdmin && (
            <Button
              type="button"
              data-slot="sidebar-quick-add"
              onClick={() => setAddOpen(true)}
              className="h-10 w-full justify-start gap-2 rounded-full pl-3 pr-2"
            >
              <span className="grid h-[30px] w-[30px] shrink-0 place-items-center rounded-full bg-primary-foreground/15">
                <Plus className="h-4 w-4" />
              </span>
              <span className="wb-nav-label truncate">{t('nav.quickAdd')}</span>
            </Button>
          )}

          <button
            type="button"
            data-slot="sidebar-profile-trigger"
            onClick={() => setProfileOpen(true)}
            className="flex w-full items-center gap-2.5 rounded-full px-2 py-1.5 text-left transition-colors hover:bg-accent"
          >
            <Avatar className="h-8 w-8 shrink-0 rounded-full">
              <AvatarFallback className="bg-secondary text-[11px] font-semibold text-secondary-foreground">
                {me?.username?.slice(0, 2).toUpperCase() || <UserIcon className="h-4 w-4" />}
              </AvatarFallback>
            </Avatar>
            <span className="wb-sidebar-foot-text min-w-0 flex-1">
              <span className="block truncate text-[13px] font-medium leading-tight">
                {me?.username || t('nav.profile')}
              </span>
              <span className="block truncate text-[11px] text-muted-foreground">
                {t('nav.profile')}
              </span>
            </span>
          </button>
        </div>
      </aside>

      <AddAccountDialog
        open={addOpen}
        onOpenChange={setAddOpen}
        onSuccess={() => {
          /* 账号页会在打开时自行刷新 */
        }}
      />
      <ProfileDialog
        open={profileOpen}
        onOpenChange={setProfileOpen}
        accountCount={accountCount}
        runtimeVersion={runtimeVersion}
      />
    </>
  );
}
