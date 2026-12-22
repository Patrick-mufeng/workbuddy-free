import * as React from 'react';

import {cn} from '@/lib/utils';

function Textarea({className, ...props}: React.ComponentProps<'textarea'>) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(
          'placeholder:text-muted-foreground flex field-sizing-content min-h-16 w-full rounded-[10px] border-[1.5px] border-transparent bg-muted px-3 py-2 text-[13.5px] shadow-none transition-[background-color,border-color,box-shadow] outline-none hover:border-[var(--line-2,#d1d5dc)] focus-visible:border-primary focus-visible:bg-card focus-visible:ring-[3px] focus-visible:ring-[var(--teal-soft)] disabled:cursor-not-allowed disabled:opacity-50 read-only:bg-muted/70 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/30 aria-invalid:bg-destructive/5 md:text-[13px]',
          className,
      )}
      {...props}
    />
  );
}

export {Textarea};
