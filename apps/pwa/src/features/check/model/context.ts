import { createContext, useContext } from 'react';

import type { useOperation } from './use-operation';

export const CheckContext = createContext<ReturnType<typeof useOperation> | null>(null);

export function useCheck() {
  const value = useContext(CheckContext);
  if (!value) throw new Error('Missing check provider');
  return value;
}
