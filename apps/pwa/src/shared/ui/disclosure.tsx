import { useId, useState } from 'react';
import type { ReactNode } from 'react';

import { Collapse, UnstyledButton } from '@mantine/core';
import { IconChevronDown } from '@tabler/icons-react';

import styles from './disclosure.module.css';

type Props = { label: string; className?: string; children: ReactNode };

export function Disclosure({ label, className, children }: Props) {
  const panel = useId();
  const [open, setOpen] = useState(false);

  return (
    <div className={className}>
      <UnstyledButton
        className={styles.toggle}
        type="button"
        aria-controls={panel}
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        {label}
        <IconChevronDown size={18} aria-hidden="true" />
      </UnstyledButton>
      <Collapse
        id={panel}
        expanded={open}
        keepMountedMode="display-none"
        transitionDuration={300}
        transitionTimingFunction="ease-in-out"
        animateOpacity={false}
      >
        <div className={styles.content}>{children}</div>
      </Collapse>
    </div>
  );
}
