import { useEffect, useRef, useState } from 'react';

import { useNetwork } from '@mantine/hooks';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';

import { record } from '@/shared/analytics';

import { Failure, codeOf } from '../api/client';
import { api, ensureGuest } from '../api/runtime';
import type { Offer } from './contract';
import { activate, empty, parseActivation, sameOffer } from './pack';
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
  const [pending, setPending] = useState(read);
  function remember(value: Activation | null) {
    save(value);
    setPending(value);
  }
  const active = useRef<AbortController | null>(null);
  const query = useQuery({
    queryKey: balanceKey,
    enabled: online,
    queryFn: async ({ signal }) => {
      const result = await ensureGuest(signal, () => {
        remember(null);
        onSessionLost();
      });
      // Another tab or a previous attempt may already have credited the pack.
      if (!signal.aborted && !empty(result) && !active.current) remember(null);
      return result;
    },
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
        remember(null);
        notify();
      } finally {
        active.current = null;
      }
    },
    onError: (e) => {
      const code = codeOf(e);
      if (code === 'invalid_pack' || code === 'key_conflict' || code === 'session_required')
        remember(null);
      record({
        kind: 'request_failed',
        reason: code === 'offline' || code === 'timeout' ? code : 'response',
      });
      // A lost response can hide a committed purchase from every tab.
      refreshBalance(client);
    },
  });
  const balance = query.isError ? undefined : query.data;
  const exhausted = balance && empty(balance);
  function claim(offer: Offer) {
    if (!exhausted || pack.isPending || active.current) return;
    if (pending && !sameOffer(pending.offer, offer)) return;
    if (pending && expired(pending)) {
      remember(null);
      void query.refetch();
      return;
    }
    const value = pending ?? { key: crypto.randomUUID(), started: Date.now(), offer };
    if (!pending) record({ kind: 'trial_pack_requested' });
    remember(value);
    pack.mutate(value);
  }
  return {
    balance,
    exhausted,
    claim,
    error: query.error ? codeOf(query.error) : null,
    claiming: pack.isPending,
    pendingOffer: exhausted && !pack.isPending ? pending?.offer : undefined,
    selectionChanged:
      exhausted &&
      !pending &&
      pack.isError &&
      (codeOf(pack.error) === 'invalid_pack' || codeOf(pack.error) === 'key_conflict'),
    refreshing: query.isFetching,
    refresh: () => void query.refetch(),
  };
}
