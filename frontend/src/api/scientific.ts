import { ApiError, type HttpClient, type RequestOptions } from './http';
import type { EvaluateRequest, EvaluateResponse } from './types';

/** The Scientific mode endpoint, as the UI sees it. Tests inject fakes. */
export interface ScientificApi {
  evaluate(request: EvaluateRequest, options?: RequestOptions): Promise<EvaluateResponse>;
}

function isEvaluateResponse(value: unknown): value is EvaluateResponse {
  if (typeof value !== 'object' || value === null) return false;
  const v = value as Record<string, unknown>;
  return (
    typeof v['expression'] === 'string' &&
    (v['angleUnit'] === 'degrees' || v['angleUnit'] === 'radians') &&
    typeof v['result'] === 'string' &&
    typeof v['exact'] === 'string'
  );
}

export function createScientificApi(http: HttpClient): ScientificApi {
  return {
    async evaluate(request, options) {
      const response = await http.post<unknown>('/evaluate', request, options);
      if (!isEvaluateResponse(response)) {
        throw new ApiError(
          'BAD_RESPONSE',
          'The calculator service returned an unexpected result',
          200,
        );
      }
      return response;
    },
  };
}
