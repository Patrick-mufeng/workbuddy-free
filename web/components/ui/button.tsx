import * as React from 'react';
import {Slot} from '@radix-ui/react-slot';
import {cva, type VariantProps} from 'class-variance-authority';

import {cn} from '@/lib/utils';

const buttonVariants = cva(
    /*
      按钮内图标的尺寸与清晰度在 globals.css 里统一定义（那里能利用 CSS 层级：
      显式尺寸工具类 h-3.5 / size-5 会自动覆盖默认值，不必写脆弱的
      `[&_svg:not([class*=...])]` 守卫——之前的写法编出来的选择器根本匹配不上，
      见 globals.css 中 `[data-slot="button"] svg.lucide` 的注释）。
    */
    'inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-[10px] text-[13px] font-semibold transition-all disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none shrink-0 [&_svg]:shrink-0 outline-none focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive',
    {
      variants: {
        variant: {
          default:
          'bg-primary text-primary-foreground shadow-none hover:bg-[var(--teal-2)]',
          destructive:
          'bg-destructive text-white shadow-none hover:bg-destructive/90 focus-visible:ring-destructive/20 dark:focus-visible:ring-destructive/40 dark:bg-destructive/80',
          outline:
          'border border-border bg-card shadow-none hover:bg-accent hover:text-accent-foreground',
          secondary:
          'bg-secondary text-secondary-foreground shadow-none hover:bg-secondary/80',
          ghost:
          'hover:bg-accent hover:text-accent-foreground',
          link: 'text-primary underline-offset-4 hover:underline',
        },
        size: {
          default: 'h-[34px] px-3.5 py-1.5 has-[>svg]:px-3',
          sm: 'h-8 rounded-[8px] gap-1.5 px-2.5 text-xs has-[>svg]:px-2.5',
          lg: 'h-10 rounded-[10px] px-5 has-[>svg]:px-4',
          icon: 'size-[34px]',
        },
      },
      defaultVariants: {
        variant: 'default',
        size: 'default',
      },
    },
);

function Button({
  className,
  variant,
  size,
  asChild = false,
  ...props
}: React.ComponentProps<'button'> &
  VariantProps<typeof buttonVariants> & {
    asChild?: boolean
  }) {
  const Comp = asChild ? Slot : 'button';

  return (
    <Comp
      data-slot="button"
      className={cn(buttonVariants({variant, size, className}))}
      {...props}
    />
  );
}

export {Button, buttonVariants};
