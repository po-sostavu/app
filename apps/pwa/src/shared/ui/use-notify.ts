import { createContext, useContext } from 'react';

type Notify = (kind: 'success' | 'error', message: string) => void;

export const NoticeContext = createContext<Notify | null>(null);

export function useNotify() {
  const notify = useContext(NoticeContext);
  if (!notify) throw new Error('Missing notification provider');
  return notify;
}
