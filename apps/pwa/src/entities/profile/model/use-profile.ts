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
let channel: BroadcastChannel | undefined;

function profileChannel() {
  try {
    return new BroadcastChannel(channelName);
  } catch {
    return undefined;
  }
}

export function useProfileSync() {
  const client = useQueryClient();
  useEffect(() => {
    // Releases before 0.5 kept a single profile here. Never read it into a new login.
    try {
      indexedDB.deleteDatabase('posostavu');
    } catch {
      // The browser may block storage. Profile requests only use the API.
    }
    channel = profileChannel();
    if (!channel) return;
    channel.onmessage = ({ data }) => {
      if (data === 'signed-out' || data === 'signed-in')
        void client.resetQueries({ queryKey: profileKey });
      else void client.invalidateQueries({ queryKey: profileKey });
    };
    return () => {
      channel?.close();
      channel = undefined;
    };
  }, [client]);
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

  async function update(action: Action) {
    if (!state) throw new SessionMissing();
    const body = profileBody(state, action);
    if (pending.current?.body !== body) pending.current = { body, key: crypto.randomUUID() };
    const result = await writeProfile(body, pending.current.key);
    pending.current = null;
    if (action.action !== 'share') {
      await client.cancelQueries({ queryKey: profileKey });
      client.setQueryData(profileKey, result.state);
      channel?.postMessage(
        action.action === 'login'
          ? 'signed-in'
          : action.action === 'logout' || action.action === 'delete'
            ? 'signed-out'
            : 'changed',
      );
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
    missingSession: query.error instanceof SessionMissing,
    data: state?.profile,
    provider: state?.provider,
    signedIn: state?.provider === 'vk' || state?.provider === 'yandex',
    revision: state?.revision,
    changeProfile,
    update,
  };
}
