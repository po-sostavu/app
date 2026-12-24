import { parseTicket, saveTicket } from './ticket';
import type { Ticket } from './ticket';

const name = 'posostavu-current-v1';

export function restoreTicket() {
  try {
    return parseTicket(sessionStorage.getItem(name));
  } catch {
    return null;
  }
}
export function keepTicket(ticket: Ticket | null) {
  try {
    const value = saveTicket(ticket);
    if (value) sessionStorage.setItem(name, value);
    else sessionStorage.removeItem(name);
    return true;
  } catch {
    // Uploading still works with in-memory state when storage is disabled.
    return false;
  }
}
