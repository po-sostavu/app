import { isPriceCategory } from '@/shared/api';
import type { PriceCategory } from '@/shared/api';

export interface Offer {
  id: string;
  checks: 5 | 10 | 20;
  price_rub: number;
  payment: 'test';
}

export interface Balance {
  guest?: boolean;
  free: number;
  paid: number;
  offers: Offer[];
  reset_at: string;
}

type Evidence = { reason: string; fact: string };
type Argument = Evidence & { basis: 'listed' | 'not_listed' };
type Ingredient = { name: string; role: string };
type PackagingNote = { claim: string; explanation: string };

export interface Alternative extends Evidence {
  id: number;
  title: string;
  volume_ml: number;
  shop: string;
  url: string;
  checked_on: string;
  price_rub: number | null;
  price_verified: boolean;
  price_category?: PriceCategory;
  adjacent_category?: boolean;
  indexed: boolean;
  stock: 'in_stock' | 'unknown';
  components: string[];
  fit: 'strong' | 'partial';
}

export interface Result {
  verdict: 'suitable' | 'unsuitable' | 'unclear';
  conclusion: string;
  reasons: Argument[];
  summary: string;
  common_reasons: Evidence[];
  ingredients: Ingredient[];
  label: string;
  cautions: Evidence[];
  limitations: string[];
  alternatives: Alternative[];
  incomplete: boolean;
  partial_label?: boolean;
  packaging_notes?: PackagingNote[];
}

export function object(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function text(value: unknown): value is string {
  return typeof value === 'string' && value.trim().length > 0;
}

function count(
  value: unknown,
  min: number,
  max: number = Number.MAX_SAFE_INTEGER,
): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value >= min && value <= max;
}

function list<T>(
  items: unknown,
  is: (item: unknown) => item is T,
  min: number,
  max: number,
): items is T[] {
  return Array.isArray(items) && items.length >= min && items.length <= max && items.every(is);
}

function packagingNote(value: unknown): value is PackagingNote {
  return object(value) && text(value.claim) && text(value.explanation);
}

function evidence(value: unknown): value is Evidence {
  return object(value) && text(value.reason) && text(value.fact);
}
function argument(value: unknown): value is Argument {
  return (
    evidence(value) &&
    'basis' in value &&
    (value.basis === 'listed' || value.basis === 'not_listed')
  );
}
function ingredient(value: unknown): value is Ingredient {
  return object(value) && text(value.name) && text(value.role);
}

function catalogUrl(value: unknown) {
  if (!text(value) || !URL.canParse(value)) return false;
  const url = new URL(value);
  if (
    url.protocol !== 'https:' ||
    url.port ||
    url.username ||
    url.password ||
    url.search ||
    url.hash
  )
    return false;
  return (
    (url.hostname === 'www.letu.ru' && url.pathname.startsWith('/product/')) ||
    (url.hostname === 'aravia.ru' && url.pathname.startsWith('/catalog/'))
  );
}

function alternative(value: unknown): value is Alternative {
  return (
    object(value) &&
    count(value.id, 1) &&
    text(value.title) &&
    count(value.volume_ml, 1) &&
    text(value.shop) &&
    catalogUrl(value.url) &&
    text(value.checked_on) &&
    /^\d{4}-\d{2}-\d{2}$/.test(value.checked_on) &&
    Number.isFinite(Date.parse(value.checked_on)) &&
    (value.price_rub === null || count(value.price_rub, 1)) &&
    typeof value.price_verified === 'boolean' &&
    (value.price_category === undefined ||
      (isPriceCategory(value.price_category) && value.price_rub !== null)) &&
    (value.adjacent_category === undefined ||
      value.adjacent_category === false ||
      (value.adjacent_category === true &&
        value.fit === 'strong' &&
        value.price_category !== undefined)) &&
    typeof value.indexed === 'boolean' &&
    (value.stock === 'in_stock' || value.stock === 'unknown') &&
    list(value.components, text, 1, 300) &&
    (value.fit === 'strong' || value.fit === 'partial') &&
    evidence(value)
  );
}

export function isOffer(value: unknown): value is Offer {
  return (
    object(value) &&
    text(value.id) &&
    /^[a-z0-9-]{1,48}$/.test(value.id) &&
    (value.checks === 5 || value.checks === 10 || value.checks === 20) &&
    count(value.price_rub, 1, 100000) &&
    value.payment === 'test'
  );
}

export function readBalance(value: unknown): Balance | null {
  if (
    !object(value) ||
    !count(value.free, 0, 10) ||
    !text(value.reset_at) ||
    !Number.isFinite(Date.parse(value.reset_at))
  )
    return null;
  const paid = value.paid === undefined ? value.demo : value.paid;
  if (!count(paid, 0, 32767) || (value.demo !== undefined && value.demo !== paid)) return null;
  if (value.guest === true)
    return { guest: true, free: 0, paid: 0, offers: [], reset_at: value.reset_at };
  if (value.guest !== undefined && value.guest !== false) return null;
  // An unavailable or malformed price list must not block existing checks.
  const { offers } = value;
  const valid =
    value.paid !== undefined &&
    list(offers, isOffer, 1, 3) &&
    new Set(offers.map((o) => o.id)).size === offers.length &&
    new Set(offers.map((o) => o.checks)).size === offers.length;
  return { free: value.free, paid, reset_at: value.reset_at, offers: valid ? offers : [] };
}

// Ignore additional v1 fields. Do not display a partial or unsafe payload.
export function isResult(value: unknown): value is Result {
  if (
    !object(value) ||
    !['suitable', 'unsuitable', 'unclear'].some((v) => v === value.verdict) ||
    !text(value.conclusion) ||
    !list(value.reasons, argument, value.verdict === 'unclear' ? 0 : 1, 3) ||
    !text(value.summary) ||
    !list(value.common_reasons, evidence, 1, 3) ||
    !list(value.ingredients, ingredient, 3, 80) ||
    !text(value.label) ||
    !list(value.cautions, evidence, 0, 4) ||
    !list(value.limitations, text, 1, 6) ||
    !list(value.alternatives, alternative, 0, 3) ||
    typeof value.incomplete !== 'boolean' ||
    (value.partial_label !== undefined && typeof value.partial_label !== 'boolean') ||
    (value.packaging_notes !== undefined && !list(value.packaging_notes, packagingNote, 0, 3))
  )
    return false;
  const names = new Set(value.ingredients.map((i) => i.name));
  if (
    value.partial_label &&
    (value.verdict === 'suitable' || value.reasons.some((r) => r.basis !== 'listed'))
  )
    return false;
  return (
    value.reasons.every((r) => r.basis === 'not_listed' || names.has(r.fact)) &&
    [...value.common_reasons, ...value.cautions].every((r) => names.has(r.fact))
  );
}
