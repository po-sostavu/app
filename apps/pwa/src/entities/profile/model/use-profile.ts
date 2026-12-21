import { useEffect } from 'react';

import { useQuery, useQueryClient } from '@tanstack/react-query';

import { record } from '@/shared/analytics';

import type { Preferences } from './profile';
import { accessProfile } from './storage';

const profileKey = ['local-profile'] as const;
const channelName = 'posostavu-profile';

function profileChannel() {
  try {
    return new BroadcastChannel(channelName);
  } catch {
    // Browsers without BroadcastChannel re-read IndexedDB on focus.
    return undefined;
  }
}

export function useProfile() {
  const client = useQueryClient();
  const query = useQuery({
    queryKey: profileKey,
    queryFn: () => accessProfile(),
    networkMode: 'always',
    retry: false,
    gcTime: 0,
    refetchOnWindowFocus: 'always',
  });

  useEffect(() => {
    const channel = profileChannel();
    if (!channel) return;
    channel.onmessage = () => void client.invalidateQueries({ queryKey: profileKey });
    return () => channel.close();
  }, [client]);

  async function changeProfile(revision: string | null, value: Preferences | null) {
    const profile = await accessProfile({ revision, value });
    record({ kind: value ? 'profile_saved' : 'profile_deleted' });
    await client.cancelQueries({ queryKey: profileKey });
    client.setQueryData(profileKey, profile);
    const channel = profileChannel();
    channel?.postMessage('changed');
    channel?.close();
    return profile;
  }

  return { ...query, changeProfile };
}
