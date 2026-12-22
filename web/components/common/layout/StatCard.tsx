'use client';

import {motion} from 'motion/react';
import type {ReactNode} from 'react';
import type {LucideIcon} from 'lucide-react';
import {cn} from '@/lib/utils';

/**
 * 数值语义色调。统一在此定义，避免各页面各写一套颜色，
 * 也让「好 / 注意 / 坏」在不同页面保持一致的视觉语言。
 */
export type StatTone = 'neutral' | 'success' | 'warning' | 'danger' | 'info' | 'accent';

const TONE_VALUE: Record<StatTone, string> = {
  neutral: 'text-foreground',
  success: 'text-[var(--ok-ink)]',
  warning: 'text-[var(--warn-ink)]',
  danger: 'text-[var(--bad-ink)]',
  info: 'text-[var(--sky-ink)]',
  accent: 'text-[var(--violet-ink)]',
};

/** 图标底色也随语义变化，强化区分度 */
const TONE_ICON: Record<StatTone, string> = {
  neutral: 'bg-muted text-muted-foreground',
  success: 'bg-[var(--ok-soft)] text-[var(--ok-ink)]',
  warning: 'bg-[var(--warn-soft)] text-[var(--warn-ink)]',
  danger: 'bg-[var(--bad-soft)] text-[var(--bad-ink)]',
  info: 'bg-[var(--sky-soft)] text-[var(--sky-ink)]',
  accent: 'bg-[var(--violet-soft)] text-[var(--violet-ink)]',
};

/**
 * 统计卡片 —— workbuddy-free 风格：白色浮卡 + 淡色 KPI 图标圈。
 */
export function StatCard({
  label,
  value,
  hint,
  icon: Icon,
  tone = 'neutral',
  hintTone,
  delay = 0,
}: {
  label: string;
  value: ReactNode;
  hint?: string;
  icon?: LucideIcon;
  /** 主数值的语义色调 */
  tone?: StatTone;
  /** 副文案的语义色调，默认跟随 neutral */
  hintTone?: StatTone;
  delay?: number;
}) {
  return (
    <motion.div
      initial={{opacity: 0, y: 12}}
      animate={{opacity: 1, y: 0}}
      transition={{duration: 0.35, delay}}
      className="wb-card flex min-h-[104px] flex-col px-4 py-3.5 lg:px-[18px]"
    >
      <div className="flex items-start justify-between gap-2">
        <div className="truncate pt-1.5 text-[13px] font-medium text-muted-foreground">
          {label}
        </div>
        {Icon && (
          <div
            className={cn(
              'grid h-[34px] w-[34px] shrink-0 place-items-center rounded-full',
              TONE_ICON[tone],
            )}
          >
            <Icon className="h-[17px] w-[17px]" />
          </div>
        )}
      </div>
      <div
        className={cn(
          'mt-auto flex items-baseline gap-1.5 pt-3.5 text-[30px] font-bold leading-none tracking-[-0.02em] tabular-nums',
          TONE_VALUE[tone],
        )}
      >
        {value}
      </div>
      {hint && (
        <div
          className={cn(
            'mt-2 min-h-5 text-[12.5px]',
            hintTone ? TONE_VALUE[hintTone] : 'text-muted-foreground',
          )}
        >
          {hint}
        </div>
      )}
    </motion.div>
  );
}
