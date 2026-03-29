import type { GetAssetStatusResponse } from '../types/api';

const BASE_URL = '/api/v1';

export async function getAssetStatus(
  assetId: string,
): Promise<GetAssetStatusResponse> {
  const response = await fetch(`${BASE_URL}/assets/${assetId}/status`, {
    method: 'GET',
  });

  if (!response.ok) {
    const text = await response.text();
    throw new Error(text || `HTTP ${response.status}`);
  }

  return (await response.json()) as GetAssetStatusResponse;
}
