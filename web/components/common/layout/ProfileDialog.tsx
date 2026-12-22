'use client';

import {Link2, Users, LogOut as LogOutIcon, ShieldAlert as ShieldAlertIcon, FolderGit2, MessageCircleIcon} from 'lucide-react';
import Link from 'next/link';

import packageJson from '../../../package.json';
import {useThemeUtils} from '@/hooks/use-theme-utils';
import {useAuth} from '@/lib/auth-context';
import {authApi, errText} from '@/lib/api';
import {useT} from '@/lib/i18n/provider';
import {notify} from '@/lib/toast';
import {CountingNumber} from '@/components/animate-ui/text/counting-number';
import {Button} from '@/components/ui/button';
import {Badge} from '@/components/ui/badge';
import {Separator} from '@/components/ui/separator';
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/animate-ui/radix/dialog';
import {Avatar, AvatarFallback} from '@/components/ui/avatar';
import {ConfirmDialog} from '@/components/common/layout/ConfirmDialog';

const BUILD_TIME = process.env.NEXT_PUBLIC_BUILD_TIME || '';
const SystemTheme = {LIGHT: 'light', DARK: 'dark'} as const;

export function ProfileDialog({
  open,
  onOpenChange,
  accountCount,
  runtimeVersion,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  accountCount: number | null;
  runtimeVersion: string | null;
}) {
  const themeUtils = useThemeUtils();
  const {me, logout} = useAuth();
  const t = useT();

  const handleLogout = () => {
    logout();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        showCloseButton
        className="max-w-[520px]"
        onOpenAutoFocus={(event) => {
          // 阻止自动聚焦到「退出登录」，否则按钮会出现焦点圈，易被误触
          event.preventDefault();
        }}
      >
        <DialogHeader>
          <DialogTitle>{t('profile.title')}</DialogTitle>
          <DialogDescription>{t('profile.desc')}</DialogDescription>
        </DialogHeader>
        <DialogBody className="max-h-[min(72vh,560px)]">
          <div className="space-y-5 px-5 pb-4">
            {me && (
              <div className="space-y-4">
                <div className="flex items-start justify-between gap-3">
                  <div className="flex min-w-0 items-center gap-3">
                    <Avatar className="size-12 rounded-full">
                      <AvatarFallback className="bg-secondary text-sm font-semibold text-secondary-foreground">
                        {me.username?.slice(0, 2).toUpperCase() || 'U'}
                      </AvatarFallback>
                    </Avatar>
                    <div className="min-w-0">
                      <div className="truncate text-[15px] font-semibold text-foreground">
                        {me.username}
                      </div>
                      <div className="truncate text-xs text-muted-foreground">workbuddy-free</div>
                      <div className="mt-2 flex flex-wrap items-center gap-1.5">
                        <Badge variant="secondary" className="h-5 rounded-full px-2 text-[10px]">
                          {me.role === 'admin' ? t('profile.roleAdmin') : t('profile.roleViewer')}
                        </Badge>
                      </div>
                    </div>
                  </div>
                  <ConfirmDialog
                    title={t('profile.logoutTitle')}
                    description={t('profile.logoutDesc')}
                    confirmText={t('profile.logout')}
                    destructive
                    onConfirm={handleLogout}
                    trigger={
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-8 shrink-0 rounded-full text-muted-foreground hover:text-destructive"
                      >
                        <LogOutIcon className="size-3.5" />
                        {t('profile.logout')}
                      </Button>
                    }
                  />
                </div>

                <div className="mt-2 flex justify-end">
                  <ConfirmDialog
                    title={t('profile.revokeTitle')}
                    description={t('profile.revokeDesc')}
                    confirmText={t('profile.revoke')}
                    destructive
                    onConfirm={async () => {
                      try {
                        await authApi.revokeSessions();
                        notify.ok(t('profile.revoked'));
                        onOpenChange(false);
                        logout();
                      } catch (e) {
                        notify.err(errText(e));
                      }
                    }}
                    trigger={
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-8 shrink-0 rounded-full text-muted-foreground hover:text-[var(--warn-ink)]"
                        title={t('profile.revokeHint')}
                      >
                        <ShieldAlertIcon className="size-3.5" />
                        {t('profile.revoke')}
                      </Button>
                    }
                  />
                </div>

                <Separator />

                <div className="space-y-2">
                  <div className="text-[11px] font-medium text-muted-foreground">
                    {t('profile.poolOverview')}
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    <div className="inline-flex items-center gap-2 rounded-full bg-muted px-3 py-2">
                      <Users className="size-3.5 text-muted-foreground" />
                      <span className="text-xs font-medium text-foreground">
                        {t('profile.managedAccounts')}
                      </span>
                      <span className="text-xs font-semibold tabular-nums text-foreground">
                        {accountCount === null ? (
                          '—'
                        ) : (
                          <CountingNumber
                            number={accountCount}
                            fromNumber={0}
                            transition={{stiffness: 200, damping: 25}}
                          />
                        )}
                      </span>
                    </div>
                  </div>
                </div>

                <div className="space-y-2">
                  <div className="text-[11px] font-medium text-muted-foreground">
                    {t('profile.systemSettings')}
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    <button
                      type="button"
                      onClick={themeUtils.toggle}
                      className="inline-flex items-center gap-2 rounded-full bg-muted px-3 py-2 transition-colors hover:bg-accent"
                    >
                      {themeUtils.getIcon('size-3.5 text-muted-foreground')}
                      <span className="text-xs font-medium text-foreground">
                        {themeUtils.getSystemTheme() === SystemTheme.LIGHT
                          ? t('theme.light')
                          : t('theme.dark')}
                      </span>
                    </button>
                  </div>
                </div>
              </div>
            )}

            <div className="space-y-2">
              <div className="text-[11px] font-medium text-muted-foreground">
                {t('profile.quickLinks')}
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <Link
                  href="https://linux.do"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-2 rounded-full bg-muted px-3 py-2 transition-colors hover:bg-accent"
                  title={t('profile.communityTitle')}
                >
                  <Users className="size-3.5 text-muted-foreground" />
                  <span className="text-xs font-medium text-foreground">{t('profile.community')}</span>
                </Link>
                <Link
                  href="https://github.com/Sliverkiss/workbuddy2api"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-2 rounded-full bg-muted px-3 py-2 transition-colors hover:bg-accent"
                >
                  <FolderGit2 className="size-3.5 text-muted-foreground" />
                  <span className="text-xs font-medium text-foreground">workbuddy2api</span>
                </Link>
                <Link
                  href="https://github.com/linux-do/cdk"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-2 rounded-full bg-muted px-3 py-2 transition-colors hover:bg-accent"
                >
                  <Link2 className="size-3.5 text-muted-foreground" />
                  <span className="text-xs font-medium text-foreground">{t('profile.uiReference')}</span>
                </Link>
                <Link
                  href="/settings"
                  className="inline-flex items-center gap-2 rounded-full bg-muted px-3 py-2 transition-colors hover:bg-accent"
                >
                  <MessageCircleIcon className="size-3.5 text-muted-foreground" />
                  <span className="text-xs font-medium text-foreground">{t('profile.help')}</span>
                </Link>
              </div>
            </div>

            <Separator />

            <div className="space-y-2">
              <div className="text-xs font-medium">{t('profile.about')}</div>
              <div className="space-y-1.5">
                <div className="text-[11px] font-light text-muted-foreground">
                  {runtimeVersion
                    ? `Version ${runtimeVersion}`
                    : `Version ${packageJson.version}${t('profile.versionFallback')}`}
                  {BUILD_TIME ? `, Build At ${BUILD_TIME}` : ''}
                </div>
                <div className="text-[11px] font-light leading-5 text-muted-foreground">
                  {t('profile.aboutDesc')}
                </div>
              </div>
            </div>
          </div>
        </DialogBody>
      </DialogContent>
    </Dialog>
  );
}
