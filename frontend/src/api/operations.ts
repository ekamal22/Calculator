import { ApiError, type HttpClient, type RequestOptions } from './http';

export type Operation =
  'add' | 'subtract' | 'multiply' | 'divide' | 'power' | 'sqrt' | 'percent' | 'negate';
export interface OperationRequest {
  operation: Operation;
  operands: string[];
}
export interface OperationResponse extends OperationRequest {
  result: string;
  exact: string;
}
export interface OperationsApi {
  apply(request: OperationRequest, options?: RequestOptions): Promise<OperationResponse>;
}

function matchesResponse(value: unknown, request: OperationRequest): value is OperationResponse {
  if (typeof value !== 'object' || value === null) return false;
  const v = value as Record<string, unknown>;
  return (
    v['operation'] === request.operation &&
    Array.isArray(v['operands']) &&
    v['operands'].length === request.operands.length &&
    v['operands'].every((operand, i) => operand === request.operands[i]) &&
    typeof v['result'] === 'string' &&
    v['result'].length > 0 &&
    typeof v['exact'] === 'string' &&
    v['exact'].length > 0
  );
}
export function createOperationsApi(http: HttpClient): OperationsApi {
  return {
    async apply(request, options) {
      const response = await http.post<unknown>('/operations', request, options);
      if (!matchesResponse(response, request)) {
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
