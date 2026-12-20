import { useEffect, useRef } from 'react';

import { useNetwork } from '@mantine/hooks';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';

import { record } from '@/shared/analytics';

import { Failure, codeOf } from '../api/client';
import { api, ensureGuest } from '../api/runtime';
import { activate, empty, parseActivation } from './pack';
import type { Activation } from './pack';
import { expired } from './ticket';

export const balanceKey = ['guest-balance'] as const;
const channelName = 'posostavu-balance';
const activationName = 'posostavu-pack-v1';

function read() {
  try {
    return parseActivation(sessionStorage.getItem(activationName));
  } catch {
    return null;
  }
}

function save(value: Activation | null) {
  try {
    if (value) sessionStorage.setItem(activationName, JSON.stringify(value));
    else sessionStorage.removeItem(activationName);
  } catch {
    // We can still repeat with the same key while this tab is open.
  }
}

function openChannel() {
  try {
    return new BroadcastChannel(channelName);
  } catch {
    return null;
  }
}

function notify() {
  const channel = openChannel();
  channel?.postMessage('changed');
  channel?.close();
}

export function refreshBalance(client: QueryClient) {
  void client.invalidateQueries({ queryKey: balanceKey });
  notify();
}

export function useAllowance(onSessionLost: () => void) {
  const client = useQueryClient();
  const { online } = useNetwork();
  const pending = useRef<Activation | null>(null);
  const active = useRef<AbortController | null>(null);
  const query = useQuery({
    queryKey: balanceKey,
    enabled: online,
    queryFn: ({ signal }) =>
      ensureGuest(signal, () => {
        pending.current = null;
        save(null);
        onSessionLost();
      }),
    networkMode: 'always',
    retry: false,
    refetchOnWindowFocus: 'always',
    refetchOnReconnect: false,
    refetchInterval: ({ state }) => {
      if (!state.data || state.error) return false;
      const ms = Date.parse(state.data.reset_at) - Date.now();
      return ms > 0 ? Math.min(ms + 1000, 2147480000) : 60000;
    },
  });
  useEffect(() => {
    const channel = openChannel();
    if (channel) channel.onmessage = () => void client.invalidateQueries({ queryKey: balanceKey });
    return () => {
      channel?.close();
      active.current?.abort();
    };
  }, [client]);

  const pack = useMutation({
    networkMode: 'always',
    gcTime: 0,
    retry: false,
    mutationFn: async (value: Activation) => {
      const controller = new AbortController();
      active.current = controller;
      try {
        if (!navigator.onLine) throw new Failure('offline');
        const balance = await activate(api, value, controller.signal);
        await client.cancelQueries({ queryKey: balanceKey });
        client.setQueryData(balanceKey, balance);
        pending.current = null;
        save(null);
        notify();
      } finally {
        active.current = null;
      }
    },
    onError: (e) => {
      const code = codeOf(e);
      record({
        kind: 'request_failed',
        reason: code === 'offline' || code === 'timeout' ? code : 'response',
      });
      void client.invalidateQueries({ queryKey: balanceKey });
    },
  });
  const balance = query.isError ? undefined : query.data;
  const exhausted = balance && empty(balance);
  const resetPack = pack.reset;
  useEffect(() => {
    // A follow-up GET can confirm activation after the POST response was lost.
    if (!balance || pack.isPending || empty(balance)) return;
    if (pack.isError) resetPack();
    if (!(pending.current || read())) return;
    pending.current = null;
    save(null);
    notify();
  }, [balance, pack.isPending, pack.isError, resetPack]);
  function claim() {
    if (!exhausted || pack.isPending || active.current) return;
    let value = pending.current ?? read();
    if (!value || expired(value)) {
      value = { key: crypto.randomUUID(), started: Date.now() };
      record({ kind: 'demo_requested' });
    }
    pending.current = value;
    save(value);
    pack.mutate(value);
  }
  return {
    balance,
    exhausted,
    claim,
    error: query.error ? codeOf(query.error) : null,
    claiming: pack.isPending,
    claimFailed: pack.isError && exhausted,
    refreshing: query.isFetching,
    refresh: () => void query.refetch(),
  };
}
