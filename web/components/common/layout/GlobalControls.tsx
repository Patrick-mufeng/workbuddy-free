'use client';

import {useEffect, useState} from 'react';
import {Moon, Sun} from 'lucide-react';

import {CommandPalette} from '@/components/common/layout/CommandPalette';
import {LanguageToggle} from '@/components/common/layout/LanguageToggle';
import {RealmToggle} from '@/components/common/layout/RealmToggle';
import {useThemeUtils} from '@/hooks/use-theme-utils';

export function GlobalControls() {
  const themeUtils = useThemeUtils();
  const [mounted, setMounted] = useState(false);
  useEffect(() => setMounted(true), []);

  return (
    <div data-slot="global-controls" className="flex flex-wrap items-center justify-end gap-1.5">
      <CommandPalette />
      <LanguageToggle />
      <RealmToggle />
      <button
        type="button"
        data-slot="theme-toggle"
        onClick={themeUtils.toggle}
        title={mounted ? themeUtils.getAction() : undefined}
        aria-label={mounted ? themeUtils.getAction() : 'theme'}
        className="inline-flex h-6 w-6 items-center justify-center rounded-full border border-border/60 bg-muted/60 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
      >
        <Moon className="h-3.5 w-3.5 dark:hidden" />
        <Sun className="hidden h-3.5 w-3.5 dark:block" />
      </button>
    </div>
  );
}
