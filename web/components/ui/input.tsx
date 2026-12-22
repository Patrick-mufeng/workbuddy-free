import * as React from 'react';

import {cn} from '@/lib/utils';

function Input({className, type, ...props}: React.ComponentProps<'input'>) {
  return (
    <input
      type={type}
      data-slot="input"
      className={cn(
          'file:text-foreground placeholder:text-muted-foreground placeholder:text-xs selection:bg-primary selection:text-primary-foreground flex h-[38px] w-full min-w-0 rounded-[10px] border-[1.5px] border-transparent bg-muted px-3 py-1 text-[13.5px] shadow-none transition-[background-color,border-color,box-shadow] outline-none file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 read-only:bg-muted/70 md:text-[13px]',
          'hover:border-[var(--line-2,#d1d5dc)] focus-visible:border-primary focus-visible:bg-card focus-visible:ring-[3px] focus-visible:ring-[var(--teal-soft)]',
          'aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/30 aria-invalid:bg-destructive/5',
          className,
      )}
      {...props}
    />
  );
}

export {Input};
