import { useCallback, useEffect, useRef, useState } from 'react';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { accessProfile, useProfile } from '@/entities/profile';

import { record } from '@/shared/analytics';
import type { ImageRegion } from '@/shared/image';

import { Failure, codeOf } from '../api/client';
import { api, ensureGuest } from '../api/runtime';
import { collect, transmit } from './operation';
import type { LabelFrame } from './original';
import {
  clearOriginals,
  pruneOriginals,
  readOriginal,
  removeOriginal,
  storeOriginal,
} from './original-store';
import { clearAppTicket, keepTicket, restoreTicket } from './session';
import { expired, lifetime, originalRef } from './ticket';
import type { Ticket } from './ticket';
import { balanceKey, refreshBalance, useAllowance } from './use-allowance';

export type LabelPhoto = Readonly<{ original: LabelFrame; upload: LabelFrame; crop?: ImageRegion }>;
type Attempt = { ticket: Ticket; repeat: boolean; signal: AbortSignal };

const resultKey = (key?: string) => ['check', key] as const;

function report(error: unknown) {
  const code = codeOf(error);
  if (code === 'cancelled') return;
  record({
    kind: 'request_failed',
    reason: code === 'offline' || code === 'timeout' ? code : 'response',
  });
}

export function useOperation() {
  const client = useQueryClient();
  const { data: profile, provider, signedIn, missingSession } = useProfile();
  const lastIdentity = useRef(provider);
  const [photo, setPhoto] = useState<LabelPhoto | null>(null);
  const [original, setOriginal] = useState<LabelFrame | null>(null);
  const [ticket, setTicket] = useState(restoreTicket);
  const frame = ticket && originalRef(ticket);
  const frameKey = frame?.key;
  const frameStarted = frame?.started;
  const active = useRef<AbortController | null>(null);
  const remember = useCallback((value: Ticket | null) => {
    const persisted = keepTicket(value);
    setTicket(value);
    return persisted;
  }, []);
  const post = useMutation({
    networkMode: 'always',
    retry: false,
    gcTime: 0,
    mutationFn: async ({ ticket: next, repeat, signal }: Attempt) => {
      if (!signedIn) throw new Failure('login_required');
      if (!photo && !next.source) throw new Failure('invalid_photo');
      if (!navigator.onLine) throw new Failure('offline');
      if (!repeat && !next.source) {
        const balance = await ensureGuest(signal);
        client.setQueryData(balanceKey, balance);
        if (balance.guest) throw new Failure('login_required');
        if (!balance.free && !balance.paid) throw new Failure('limit_exhausted');
      }
      const current = await accessProfile(signal);
      if (!current || current.revision !== next.revision) throw new Failure('changed');
      if (signal.aborted) throw new Failure('cancelled');
      const persisted = remember(next);
      if (persisted && !next.source && photo) storeOriginal(next, photo.original, signal);
      const values = { preferences: current.preferences, budget: current.budget };
      if (!repeat && !next.source) record({ kind: 'photo_submitted' });
      const result = await transmit(next, repeat, signal, api, (key) => {
        if (next.source) return api.recalculate(values, next.source, key, signal);
        if (!photo) throw new Failure('invalid_photo');
        return api.check({ ...values, photo: photo.upload.blob }, key, signal);
      });
      if (signal.aborted) return;
      if (result) {
        client.setQueryData(resultKey(next.key), result);
        refreshBalance(client);
      }
      remember({ ...next, accepted: true });
    },
    onError: (e) => {
      report(e);
      if (['limit_exhausted', 'session_required', 'login_required'].includes(codeOf(e)))
        void client.invalidateQueries({ queryKey: balanceKey });
    },
  });
  const status = useQuery({
    queryKey: resultKey(ticket?.key),
    enabled: signedIn && !!ticket && !!profile && !post.isPending && !post.isError,
    retry: false,
    gcTime: 0,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    networkMode: 'always',
    queryFn: async ({ signal }) => {
      if (!ticket || expired(ticket)) throw new Failure('result_not_found');
      if (!navigator.onLine) throw new Failure('offline');
      try {
        const result = await collect(api, ticket, signal);
        if (!signal.aborted) refreshBalance(client);
        return result;
      } catch (error) {
        report(error);
        throw error;
      }
    },
  });

  const resetPost = post.reset;
  const forget = useCallback(() => {
    active.current?.abort();
    active.current = null;
    resetPost();
    setPhoto(null);
    setOriginal(null);
    if (frameKey) removeOriginal(frameKey);
    remember(null);
    client.removeQueries({ queryKey: ['check'] });
  }, [client, remember, resetPost, frameKey]);

  const allowance = useAllowance(signedIn, missingSession, () => {
    clearAppTicket();
    clearOriginals();
    if (ticket) forget();
  });
  const clearAllowance = allowance.clear;
  useEffect(() => pruneOriginals(), []);
  useEffect(() => {
    if (provider === 'guest') {
      clearAppTicket();
      clearOriginals();
    }
  }, [provider]);
  useEffect(() => {
    const previous = lastIdentity.current;
    lastIdentity.current = provider;
    if (previous === undefined || previous === provider) return;
    if (previous !== 'guest') {
      forget();
      clearAllowance();
    }
  }, [provider, forget, clearAllowance]);
  useEffect(() => {
    if (!ticket) return;
    const timeout = setTimeout(
      () => {
        clearAppTicket(ticket.key);
        void client.invalidateQueries({ queryKey: resultKey(ticket.key) });
      },
      Math.max(0, ticket.started + lifetime - Date.now()),
    );
    return () => clearTimeout(timeout);
  }, [ticket, client]);
  useEffect(() => {
    if (!frameKey || frameStarted === undefined) return;
    const timeout = setTimeout(
      () => {
        removeOriginal(frameKey);
        setOriginal(null);
      },
      Math.max(0, frameStarted + lifetime - Date.now()),
    );
    return () => clearTimeout(timeout);
  }, [frameKey, frameStarted]);
  useEffect(() => () => active.current?.abort(), []);
  useEffect(() => {
    if (profile === null) {
      active.current?.abort();
      keepTicket(null);
      client.removeQueries({ queryKey: ['check'], type: 'inactive' });
    }
  }, [profile, client]);

  if (profile === null && ticket) {
    setTicket(null);
    setPhoto(null);
    setOriginal(null);
  } else if (ticket && status.data && photo) {
    // Drop the transport copy after success. No photo is stored in the ticket.
    setOriginal(expired(ticket) ? null : photo.original);
    setPhoto(null);
  }

  const busy = post.isPending || status.isFetching;
  const problem = post.error ?? status.error;
  const code = problem ? codeOf(problem) : null;
  const outdated = Boolean(ticket && profile && profile.revision !== ticket.revision);
  const valid = signedIn && !!ticket && !expired(ticket) && !!profile;
  const result = valid && !outdated && !code ? status.data : undefined;
  // Only restore after the API has confirmed access to this result.
  useEffect(() => {
    if (!result || original || !frameKey || frameStarted === undefined) return;
    let current = true;
    void readOriginal({ key: frameKey, started: frameStarted }).then((saved) => {
      if (current && saved) setOriginal(saved);
    });
    return () => {
      current = false;
    };
  }, [result, original, frameKey, frameStarted]);
  const source = valid ? (status.data ? ticket.key : ticket.source) : undefined;

  function choose(value: LabelPhoto | null) {
    if (busy) return;
    forget();
    setPhoto(value);
  }

  function submit(repeat = false, revision = profile?.revision, from?: string) {
    if (
      !signedIn ||
      !profile ||
      !revision ||
      (!photo && !from && !ticket?.source) ||
      busy ||
      active.current
    )
      return;
    const next = repeat
      ? ticket
      : {
          key: crypto.randomUUID(),
          revision,
          started: Date.now(),
          accepted: false,
          source: from,
          original: from && ticket ? originalRef(ticket) : undefined,
        };
    if (!next || next.revision !== revision) return;
    const controller = new AbortController();
    active.current = controller;
    const timer = setTimeout(() => controller.abort(), 90000);
    post.mutate(
      { ticket: next, repeat, signal: controller.signal },
      {
        onSettled: () => {
          clearTimeout(timer);
          if (active.current === controller) active.current = null;
        },
      },
    );
  }

  function retry() {
    if (!ticket) {
      submit();
      return;
    }
    if (busy || active.current) return;
    if (!ticket.accepted && (photo || ticket.source) && !outdated && !expired(ticket)) submit(true);
    else if (post.isError) post.reset();
    else void status.refetch();
  }

  return {
    photo,
    original: result && frame && !expired(frame) ? original : null,
    choose,
    ticket,
    result,
    code,
    outdated,
    busy,
    sending: post.isPending,
    recalculating: !!ticket?.source,
    canReassess: !!source && !busy,
    reassess: (revision?: string) => {
      if (source) submit(false, revision, source);
    },
    allowance,
    needsLogin: !signedIn || !!allowance.balance?.guest,
    submit: () => submit(),
    retry,
    forget,
  };
}
