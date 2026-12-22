'use client';

import {useEffect} from 'react';
import {useRouter} from 'next/navigation';
import {Sidebar} from '@/components/common/layout/Sidebar';
import {WhatsNewDialog} from '@/components/common/layout/WhatsNewDialog';
import {RealmProvider} from '@/lib/realm-context';
import {useAuth} from '@/lib/auth-context';

export default function MainLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const {me, loading} = useAuth();
  const router = useRouter();

  // 仅在确认未登录时跳转；不阻塞内容渲染，避免每次切页闪一下
  useEffect(() => {
    if (!loading && !me) router.replace('/login');
  }, [loading, me, router]);

  return (
    <RealmProvider>
      <div className="wb-shell" data-slot="app-shell">
        <Sidebar />
        <main className="wb-well" data-slot="app-well">
          <div className="wb-scroll scroll-slim">
            <div className="@container/main flex min-h-0 w-full flex-1 flex-col gap-4 pb-2 md:gap-5">
              {children}
            </div>
          </div>
        </main>
      </div>
      {/* 升级后的「本次更新」公告：每个版本只弹一次（按 localStorage 记录的版本号）。 */}
      <WhatsNewDialog />
    </RealmProvider>
  );
}
