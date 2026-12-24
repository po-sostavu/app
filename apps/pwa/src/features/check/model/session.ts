import { isIosStandalone, standaloneDisplay } from '@/shared/browser';

import { parseTicket, saveTicket } from './ticket';
import type { Ticket } from './ticket';

const name = 'posostavu-current-v1';
const installed = () => standaloneDisplay.matches || isIosStandalone();

// A standalone launch may start a fresh tab. Keep only the current receipt.
export function clearAppTicket(key?: string) {
  try {
    const saved = key && parseTicket(localStorage.getItem(name));
    if (!saved || saved.key === key) localStorage.removeItem(name);
  } catch {
    // The browser may restrict persistent storage.
  }
}

export function restoreTicket() {
  try {
    const ticket = parseTicket(sessionStorage.getItem(name));
    if (ticket) return ticket;
  } catch {
    // The installed app may still have the receipt.
  }
  if (!installed()) return null;
  try {
    const previous = parseTicket(localStorage.getItem(name));
    if (previous?.accepted) return previous;
    clearAppTicket();
    return null;
  } catch {
    return null;
  }
}
export function keepTicket(ticket: Ticket | null) {
  const value = saveTicket(ticket);
  let persisted = false;
  try {
    if (value) sessionStorage.setItem(name, value);
    else sessionStorage.removeItem(name);
    persisted = true;
  } catch {
    // Uploading still works with in-memory state when storage is disabled.
  }
  if (installed()) {
    try {
      if (value && ticket?.accepted) localStorage.setItem(name, value);
      else localStorage.removeItem(name);
      persisted = true;
    } catch {
      // Session storage is enough for a reload in the same window.
    }
  }
  return persisted;
}
