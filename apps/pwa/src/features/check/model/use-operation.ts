import { useCallback, useEffect, useRef, useState } from 'react';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { accessProfile, useProfile } from '@/entities/profile';

import { record } from '@/shared/analytics';

import { Failure, codeOf } from '../api/client';
import { api, ensureGuest } from '../api/runtime';
import { collect, transmit } from './operation';
import { keepTicket, restoreTicket } from './session';
import { expired } from './ticket';
import type { Ticket } from './ticket';

export type LabelPhoto = Readonly<{ blob: Blob; width: number; height: number }>;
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
  const { data: profile } = useProfile();
  const [photo, setPhoto] = useState<LabelPhoto | null>(null);
  const [ticket, setTicket] = useState(restoreTicket);
  const active = useRef<AbortController | null>(null);
  const remember = useCallback((value: Ticket | null) => {
    keepTicket(value);
    setTicket(value);
  }, []);
  const post = useMutation({
    networkMode: 'always',
    retry: false,
    gcTime: 0,
    mutationFn: async ({ ticket: next, repeat, signal }: Attempt) => {
      if (!photo) throw new Failure('invalid_photo');
      if (!navigator.onLine) throw new Failure('offline');
      if (!repeat) {
        const balance = await ensureGuest(signal);
        if (!balance.free && !balance.demo) throw new Failure('limit_exhausted');
      }
      const current = await accessProfile();
      if (!current || current.revision !== next.revision) throw new Failure('changed');
      if (signal.aborted) throw new Failure('cancelled');
      remember(next);
      if (!repeat) record({ kind: 'photo_submitted' });
      const result = await transmit(next, repeat, signal, api, (key) =>
        api.check(
          { preferences: current.preferences, budget: current.budget, photo: photo.blob },
          key,
          signal,
        ),
      );
      if (signal.aborted) return;
      if (result) client.setQueryData(resultKey(next.key), result);
      remember({ ...next, accepted: true });
    },
    onError: report,
  });
  const status = useQuery({
    queryKey: resultKey(ticket?.key),
    enabled: !!ticket && !!profile && !post.isPending && !post.isError,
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
        return await collect(api, ticket, signal);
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
    remember(null);
    client.removeQueries({ queryKey: ['check'] });
  }, [client, remember, resetPost]);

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
  }
  if (ticket && status.data && photo) setPhoto(null);

  const busy = post.isPending || status.isFetching;
  const problem = post.error ?? status.error;
  const code = problem ? codeOf(problem) : null;
  const outdated = Boolean(ticket && profile && profile.revision !== ticket.revision);
  const result = profile && ticket && !outdated ? status.data : undefined;

  function choose(value: LabelPhoto | null) {
    if (busy) return;
    forget();
    setPhoto(value);
  }

  function submit(repeat = false) {
    if (!profile || !photo || busy || active.current) return;
    const next = repeat
      ? ticket
      : {
          key: crypto.randomUUID(),
          revision: profile.revision,
          started: Date.now(),
          accepted: false,
        };
    if (!next || next.revision !== profile.revision) return;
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
    if (!ticket.accepted && photo && !outdated && !expired(ticket)) submit(true);
    else if (post.isError) post.reset();
    else void status.refetch();
  }

  return {
    photo,
    choose,
    ticket,
    result,
    code,
    outdated,
    busy,
    sending: post.isPending,
    submit: () => submit(),
    retry,
    forget,
  };
}
