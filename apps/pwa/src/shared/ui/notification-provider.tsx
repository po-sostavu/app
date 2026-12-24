import { useCallback, useEffect, useState } from 'react';
import type { ReactNode } from 'react';

import { Notification, Portal, Transition } from '@mantine/core';
import { IconCheck, IconExclamationMark } from '@tabler/icons-react';

import styles from './notification-provider.module.css';
import { NoticeContext } from './use-notify';

type Notice = { kind: 'success' | 'error'; message: string };

export function NotificationProvider({ children }: { children: ReactNode }) {
  const [notice, setNotice] = useState<Notice | null>(null);
  const [visible, setVisible] = useState(false);
  const notify = useCallback((kind: Notice['kind'], message: string) => {
    setNotice({ kind, message });
    setVisible(true);
  }, []);
  const error = notice?.kind === 'error';
  useEffect(() => {
    if (!notice || !visible) return;
    const timer = setTimeout(() => setVisible(false), error ? 7000 : 3500);
    return () => clearTimeout(timer);
  }, [notice, visible, error]);

  return (
    <NoticeContext value={notify}>
      {children}
      <Portal>
        <Transition mounted={visible} transition="slide-down" duration={180}>
          {(style) => (
            <Notification
              style={style}
              className={styles.notice}
              role={error ? 'alert' : 'status'}
              color={error ? 'red' : 'eco'}
              icon={error ? <IconExclamationMark size={18} /> : <IconCheck size={18} />}
              withBorder
              onClose={() => setVisible(false)}
              closeButtonProps={{ 'aria-label': 'Закрыть уведомление', size: 44 }}
            >
              {notice?.message}
            </Notification>
          )}
        </Transition>
      </Portal>
    </NoticeContext>
  );
}
