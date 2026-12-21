import type { ReactNode } from 'react';

import { CheckContext } from '../model/context';
import { useOperation } from '../model/use-operation';

export function CheckProvider({ children }: { children: ReactNode }) {
  const value = useOperation();
  return <CheckContext value={value}>{children}</CheckContext>;
}
