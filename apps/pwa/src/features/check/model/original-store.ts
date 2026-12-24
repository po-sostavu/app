import { savedFrame } from './original';
import type { LabelFrame } from './original';
import { expired, lifetime } from './ticket';
import type { CheckRef } from './ticket';

const store = 'originals';

// This is a best-effort copy. Do not wait for storage before sending a check.
function transaction(
  action: (frames: IDBObjectStore) => void,
  mode: IDBTransactionMode = 'readwrite',
): Promise<void> {
  return new Promise<void>((resolve, reject) => {
    const request = indexedDB.open('posostavu-checks', 1);
    request.onupgradeneeded = () => {
      request.result.createObjectStore(store).createIndex('started', 'started');
    };
    request.onerror = () => reject(request.error);
    request.onsuccess = () => {
      const db = request.result;
      try {
        const tx = db.transaction(store, mode);
        tx.oncomplete = () => resolve();
        tx.onabort = () => reject(tx.error);
        action(tx.objectStore(store));
      } catch (error) {
        reject(error);
      } finally {
        db.close();
      }
    };
  });
}

export function storeOriginal(ref: CheckRef, frame: LabelFrame, signal: AbortSignal) {
  void transaction((frames) => {
    if (!signal.aborted && !expired(ref)) {
      frames.put({ started: ref.started, ...frame }, ref.key);
    }
  }).catch(() => undefined);
}

export async function readOriginal(ref: CheckRef): Promise<LabelFrame | null> {
  let value: unknown;
  try {
    await transaction((frames) => {
      const request = frames.get(ref.key);
      request.onsuccess = () => {
        value = request.result;
      };
    }, 'readonly');
    return savedFrame(value, ref);
  } catch {
    return null;
  }
}

export function removeOriginal(key: string) {
  void transaction((frames) => frames.delete(key)).catch(() => undefined);
}

export function clearOriginals() {
  void transaction((frames) => frames.clear()).catch(() => undefined);
}

// Closed tabs cannot run expiry timers. Sweep their records on the next visit.
export function pruneOriginals() {
  void transaction((frames) => {
    const expiredKeys = frames
      .index('started')
      .openKeyCursor(IDBKeyRange.upperBound(Date.now() - lifetime));
    expiredKeys.onsuccess = () => {
      const cursor = expiredKeys.result;
      if (!cursor) return;
      frames.delete(cursor.primaryKey);
      cursor.continue();
    };
  }).catch(() => undefined);
}
