import { nextProfile, profileFrom } from './profile';
import type { Preferences, Profile } from './profile';

const database = 'posostavu';
const storeName = 'profile';
const record = 'current';

type Change = { revision: string | null; value: Preferences | null };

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

// Read the revision and write in the same transaction, including across tabs.
export async function accessProfile(change?: Change): Promise<Profile | null> {
  const db = await openDatabase();
  try {
    return await new Promise((resolve, reject) => {
      const tx = db.transaction(storeName, change ? 'readwrite' : 'readonly');
      const store = tx.objectStore(storeName);
      const request = store.get(record);
      let result: Profile | null = null;
      let error: unknown;
      request.onsuccess = () => {
        try {
          result = profileFrom(request.result);
          if (change) {
            result = nextProfile(result, change.revision, change.value);
            if (result) store.put(result, record);
            else store.delete(record);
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
