'use client';

import {motion} from 'motion/react';
import type {ReactNode} from 'react';

import {GlobalControls} from '@/components/common/layout/GlobalControls';

export function PageHeader({
  title,
  description,
  actions,
  stacked,
}: {
  title: string;
  description?: string;
  actions?: ReactNode;
  /**
   * 上下布局：标题与描述占满一整行，actions 另起一行一字排开。
   * 给按钮多的页面用（如账号页 8 个操作按钮）——默认的「标题左、按钮右」
   * 两侧挤压会让按钮区折行、尾部按钮孤零零掉到第二行。
   */
  stacked?: boolean;
}) {
  return (
    <motion.div
      data-slot="page-header"
      initial={{opacity: 0, y: -6}}
      animate={{opacity: 1, y: 0}}
      transition={{duration: 0.3}}
      className="wb-topbar flex flex-col gap-3"
    >
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0 space-y-1">
          <h1 className="truncate text-[23px] font-bold leading-tight tracking-[-0.01em]">{title}</h1>
          {description && (
            <p className="text-[13px] text-muted-foreground">{description}</p>
          )}
        </div>
        <div className="flex shrink-0 flex-wrap items-center justify-end gap-2">
          <GlobalControls />
          {actions && !stacked && (
            <div className="flex flex-wrap items-center justify-end gap-2">{actions}</div>
          )}
        </div>
      </div>
      {actions && stacked && (
        <div className="flex flex-wrap items-center justify-end gap-2 border-t border-border/60 pt-3">
          {actions}
        </div>
      )}
    </motion.div>
  );
}
