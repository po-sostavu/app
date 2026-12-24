import { ProfileConflict, profileFrom } from './profile';
import type { Profile } from './profile';

const database = 'posostavu';
const storeName = 'profile';
const record = 'current';

function openDatabase(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(database, 1);
    let blocked = false;
    request.onupgradeneeded = () => request.result.createObjectStore(storeName);
    request.onerror = () => reject(new Error('Cannot open profile storage'));
    request.onblocked = () => {
      blocked = true;
      reject(new Error('Profile storage is blocked'));
    };
    request.onsuccess = () => {
      if (blocked) request.result.close();
      else resolve(request.result);
    };
  });
}

// Only read and retire records written by the old PWA.
export async function legacyProfile(removeRevision?: string): Promise<Profile | null> {
  const db = await openDatabase();
  try {
    return await new Promise((resolve, reject) => {
      const tx = db.transaction(storeName, removeRevision ? 'readwrite' : 'readonly');
      const store = tx.objectStore(storeName);
      const request = store.get(record);
      let result: Profile | null = null;
      let error: unknown;
      request.onsuccess = () => {
        try {
          result = profileFrom(request.result);
          if (removeRevision) {
            if (result && result.revision !== removeRevision) throw new ProfileConflict();
            store.delete(record);
            result = null;
          }
        } catch (reason) {
          error = reason;
          tx.abort();
        }
      };
      tx.oncomplete = () => resolve(result);
      tx.onabort = () => reject(error ?? new Error('Profile transaction aborted'));
    });
  } finally {
    db.close();
  }
}
