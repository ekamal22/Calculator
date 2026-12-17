import { ApiError, type HttpClient, type RequestOptions } from './http';

/** A supported currency: its code and display name. */
export interface CurrencyInfo {
  code: string;
  name: string;
}

export interface CurrenciesResponse {
  currencies: CurrencyInfo[];
  /** The date the European Central Bank published the rates. */
  rateDate: string;
  stale: boolean;
  source: string;
}

export interface ConvertRequest {
  /** Plain unsigned decimal text, already validated by the form. */
  amount: string;
  from: string;
  to: string;
}

export interface ConvertResponse {
  /** The amount as the service validated it (trimmed); the answer is matched to the inputs by it. */
  amount: string;
  from: string;
  to: string;
  /** One `from` in `to`, to 6 significant digits. */
  rate: string;
  /** In the target currency's minor units, rounded once by the service. */
  result: string;
  /** The date the European Central Bank published the rates. */
  rateDate: string;
  /** When the service last retrieved them (ISO 8601, UTC). */
  fetchedAt: string;
  stale: boolean;
  source: string;
}

/** The Currency mode endpoints, as the UI sees them. Tests inject fakes. */
export interface CurrencyApi {
  currencies(options?: RequestOptions): Promise<CurrenciesResponse>;
  convert(request: ConvertRequest, options?: RequestOptions): Promise<ConvertResponse>;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

function isCurrencyInfo(value: unknown): value is CurrencyInfo {
  return isRecord(value) && typeof value['code'] === 'string' && typeof value['name'] === 'string';
}

function isCurrenciesResponse(value: unknown): value is CurrenciesResponse {
  return (
    isRecord(value) &&
    Array.isArray(value['currencies']) &&
    value['currencies'].every(isCurrencyInfo) &&
    typeof value['rateDate'] === 'string' &&
    typeof value['stale'] === 'boolean' &&
    typeof value['source'] === 'string'
  );
}

function isConvertResponse(value: unknown): value is ConvertResponse {
  return (
    isRecord(value) &&
    ['amount', 'from', 'to', 'rate', 'result', 'rateDate', 'fetchedAt', 'source'].every(
      (key) => typeof value[key] === 'string',
    ) &&
    typeof value['stale'] === 'boolean'
  );
}

function badResponse(): ApiError {
  return new ApiError('BAD_RESPONSE', 'The calculator service returned an unexpected result', 200);
}

export function createCurrencyApi(http: HttpClient): CurrencyApi {
  return {
    async currencies(options) {
      const response = await http.get<unknown>('/currencies', options);
      if (!isCurrenciesResponse(response)) throw badResponse();
      return response;
    },
    async convert(request, options) {
      const response = await http.post<unknown>('/convert', request, options);
      if (!isConvertResponse(response)) throw badResponse();
      return response;
    },
  };
}
