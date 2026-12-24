import { useEffect, useRef } from 'react';

import { useQuery, useQueryClient } from '@tanstack/react-query';

import { record } from '@/shared/analytics';

import { SessionMissing, profileBody } from './contract';
import type { Action } from './contract';
import { ProfileConflict } from './profile';
import type { Preferences } from './profile';
import { readProfile, writeProfile } from './storage';

export const profileKey = ['profile'] as const;
const channelName = 'posostavu-profile';

function profileChannel() {
  try {
    return new BroadcastChannel(channelName);
  } catch {
    return undefined;
  }
}

export function useProfile() {
  const client = useQueryClient();
  const pending = useRef<{ body: string; key: string } | null>(null);
  const query = useQuery({
    queryKey: profileKey,
    queryFn: ({ signal }) => readProfile(signal),
    networkMode: 'always',
    retry: false,
    gcTime: 0,
    staleTime: 30000,
    refetchOnWindowFocus: 'always',
    refetchOnReconnect: 'always',
  });
  const state = query.error instanceof SessionMissing ? undefined : query.data;
  useEffect(() => {
    const channel = profileChannel();
    if (!channel) return;
    channel.onmessage = () => void client.invalidateQueries({ queryKey: profileKey });
    return () => channel.close();
  }, [client]);

  async function update(action: Action) {
    if (!state) throw new SessionMissing();
    const body = profileBody(state, action);
    if (pending.current?.body !== body) pending.current = { body, key: crypto.randomUUID() };
    const result = await writeProfile(state, action, body, pending.current.key);
    pending.current = null;
    if (action.action !== 'share') {
      await client.cancelQueries({ queryKey: profileKey });
      client.setQueryData(profileKey, result.state);
      const channel = profileChannel();
      channel?.postMessage('changed');
      channel?.close();
    }
    return result;
  }

  async function changeProfile(revision: string | null, value: Preferences | null) {
    if ((state?.profile?.revision ?? null) !== revision) throw new ProfileConflict();
    const result = await update(value ? { action: 'save', value } : { action: 'delete' });
    record({ kind: value ? 'profile_saved' : 'profile_deleted' });
    return result;
  }

  return {
    ...query,
    data: state?.profile,
    provider: state?.provider,
    legacy: state?.legacy,
    revision: state?.revision,
    changeProfile,
    update,
  };
}
