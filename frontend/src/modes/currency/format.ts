import type { ConvertResponse, CurrencyInfo } from '../../api/currency';

/**
 * Display text for Currency mode. These helpers lay out strings that came from
 * the service. They never parse, round or compute a number, and never use
 * `Intl`: the service rounds once, and the browser only inserts separators.
 */

/** Inserts thousands separators into the integer part of a plain decimal string. */
export function groupThousands(decimal: string): string {
  const sign = decimal.startsWith('-') ? '-' : '';
  const unsigned = sign ? decimal.slice(1) : decimal;
  const point = unsigned.indexOf('.');
  const whole = point < 0 ? unsigned : unsigned.slice(0, point);
  const rest = point < 0 ? '' : unsigned.slice(point);
  return sign + whole.replace(/\B(?=(\d{3})+(?!\d))/g, ',') + rest;
}

const RETRIEVED = /^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})[^Z]*Z$/;

/** `2026-12-17T09:14:03Z` as `2026-12-17 09:14 UTC`; anything else is shown as received. */
export function retrievedAt(iso: string): string {
  const match = RETRIEVED.exec(iso);
  return match ? `${match[1] ?? ''} ${match[2] ?? ''} UTC` : iso;
}

export function currencyLabel(currency: CurrencyInfo): string {
  return `${currency.code} - ${currency.name}`;
}

export interface ResultLines {
  /** For example `250 USD =` */
  amount: string;
  /** For example `233.56 EUR` */
  result: string;
  /** For example `1 USD = 0.93423 EUR` */
  rate: string;
  /** The two dates, labelled: publication by the ECB and retrieval by the service. */
  dates: string;
}

/** Every line is drawn from the response alone, so a result always carries its own labels. */
export function resultLines(response: ConvertResponse): ResultLines {
  return {
    amount: `${groupThousands(response.amount)} ${response.from} =`,
    result: `${groupThousands(response.result)} ${response.to}`,
    rate: `1 ${response.from} = ${groupThousands(response.rate)} ${response.to}`,
    dates: `ECB reference rates published ${response.rateDate}. Last retrieved ${retrievedAt(response.fetchedAt)}.`,
  };
}

/** The line shown instead of the dates while a newer answer is on its way. */
export function updatingLine(response: ConvertResponse): string {
  return `Updating. Showing the previous result (rates published ${response.rateDate}).`;
}

export function staleNotice(response: ConvertResponse): string {
  return `Live rates are unavailable right now. Showing saved rates published ${response.rateDate}, last retrieved ${retrievedAt(response.fetchedAt)}.`;
}

export function announceResult(response: ConvertResponse): string {
  const { amount, result } = resultLines(response);
  const base = `${amount.replace(/ =$/, '')} is ${result}. Reference rates published ${response.rateDate}.`;
  return response.stale ? `${base} These are saved rates: live rates are unavailable.` : base;
}
