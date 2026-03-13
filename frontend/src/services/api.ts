import type {
  AuthUser,
  CreateExperimentRequest,
  UpdateExperimentRequest,
  ExperimentListParams,
  ExperimentListResponse,
  Experiment,
  ExperimentDetail,
  DuplicateCheckResponse,
  PortfolioSummary,
  CreateMetricRequest,
  UpdateMetricRequest,
  Metric,
  CreateSpendRequest,
  SpendRecord,
  CreateArtifactRequest,
  Artifact,
  CreateDecisionRequest,
  Decision,
  UpsertScoreRequest,
  Score,
  HistoryEntry,
  CreateWebhookMappingRequest,
  WebhookMapping,
  UserRole,
  ScoreWeight,
  UpdateScoreWeightsRequest,
} from '../types';

const API_BASE = import.meta.env.VITE_API_URL || '';

class ApiError extends Error {
  status: number;
  body: any;

  constructor(status: number, body: any, message: string) {
    super(message);
    this.status = status;
    this.body = body;
  }
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...options?.headers },
    ...options,
  });
  if (!res.ok) {
    const body = await res.json().catch(() => null);
    throw new ApiError(res.status, body, `API error: ${res.status}`);
  }
  if (res.status === 204) return undefined as T;
  return res.json();
}

// Experiment endpoints
export const experimentsApi = {
  create: (data: CreateExperimentRequest) =>
    request<Experiment>('/api/v1/experiments', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  list: (params?: ExperimentListParams) => {
    const searchParams = new URLSearchParams();
    if (params) {
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          searchParams.append(key, String(value));
        }
      });
    }
    const query = searchParams.toString();
    return request<ExperimentListResponse>(
      `/api/v1/experiments${query ? `?${query}` : ''}`
    );
  },

  get: (id: string) =>
    request<ExperimentDetail>(`/api/v1/experiments/${id}`),

  update: (id: string, data: UpdateExperimentRequest) =>
    request<Experiment>(`/api/v1/experiments/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  checkDuplicates: (id: string, threshold?: number) => {
    const query = threshold ? `?threshold=${threshold}` : '';
    return request<DuplicateCheckResponse>(
      `/api/v1/experiments/${id}/duplicates${query}`
    );
  },
};

// Portfolio endpoints
export const portfolioApi = {
  summary: () => request<PortfolioSummary>('/api/v1/portfolio/summary'),

  reviewExport: async (
    format: 'html' | 'json',
    periodStart?: string,
    periodEnd?: string
  ): Promise<Blob> => {
    const searchParams = new URLSearchParams({ format });
    if (periodStart) searchParams.append('period_start', periodStart);
    if (periodEnd) searchParams.append('period_end', periodEnd);

    const res = await fetch(
      `${API_BASE}/api/v1/portfolio/review-export?${searchParams.toString()}`,
      { credentials: 'include' }
    );

    if (!res.ok) {
      const body = await res.json().catch(() => null);
      throw new ApiError(res.status, body, `API error: ${res.status}`);
    }

    return res.blob();
  },
};

// Metrics endpoints
export const metricsApi = {
  create: (experimentId: string, data: CreateMetricRequest) =>
    request<Metric>(`/api/v1/experiments/${experimentId}/metrics`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  update: (experimentId: string, metricId: string, data: UpdateMetricRequest) =>
    request<Metric>(`/api/v1/experiments/${experimentId}/metrics/${metricId}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),
};

// Spend endpoints
export const spendApi = {
  create: (experimentId: string, data: CreateSpendRequest) =>
    request<SpendRecord>(`/api/v1/experiments/${experimentId}/spend`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  list: (experimentId: string) =>
    request<SpendRecord[]>(`/api/v1/experiments/${experimentId}/spend`),
};

// Artifacts endpoints
export const artifactsApi = {
  create: (experimentId: string, data: CreateArtifactRequest) =>
    request<Artifact>(`/api/v1/experiments/${experimentId}/artifacts`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  remove: (experimentId: string, artifactId: string) =>
    request<void>(`/api/v1/experiments/${experimentId}/artifacts/${artifactId}`, {
      method: 'DELETE',
    }),
};

// Decisions endpoints
export const decisionsApi = {
  create: (experimentId: string, data: CreateDecisionRequest) =>
    request<Decision>(`/api/v1/experiments/${experimentId}/decisions`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  list: (experimentId: string) =>
    request<Decision[]>(`/api/v1/experiments/${experimentId}/decisions`),
};

// Scoring endpoints
export const scoringApi = {
  upsert: (experimentId: string, data: UpsertScoreRequest) =>
    request<Score>(`/api/v1/experiments/${experimentId}/score`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
};

// History endpoints
export const historyApi = {
  list: (experimentId: string) =>
    request<HistoryEntry[]>(`/api/v1/experiments/${experimentId}/history`),
};

// Webhook mappings endpoints
export const webhookMappingsApi = {
  create: (experimentId: string, data: CreateWebhookMappingRequest) =>
    request<WebhookMapping>(`/api/v1/experiments/${experimentId}/webhook-mappings`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  list: (experimentId: string) =>
    request<WebhookMapping[]>(`/api/v1/experiments/${experimentId}/webhook-mappings`),

  remove: (experimentId: string, mappingId: string) =>
    request<void>(`/api/v1/experiments/${experimentId}/webhook-mappings/${mappingId}`, {
      method: 'DELETE',
    }),
};

// Auth endpoints
export const authApi = {
  me: () => request<AuthUser>('/api/v1/auth/me'),

  logout: () => request<void>('/api/v1/auth/logout', { method: 'POST' }),
};

// Admin endpoints
export const adminApi = {
  listUsers: () => request<AuthUser[]>('/api/v1/admin/users'),

  updateUserRole: (subjectId: string, role: UserRole) =>
    request<AuthUser>(`/api/v1/admin/users/${subjectId}/role`, {
      method: 'PATCH',
      body: JSON.stringify({ role }),
    }),

  getScoreWeights: () => request<ScoreWeight[]>('/api/v1/admin/score-weights'),

  updateScoreWeights: (weights: UpdateScoreWeightsRequest) =>
    request<ScoreWeight[]>('/api/v1/admin/score-weights', {
      method: 'PUT',
      body: JSON.stringify(weights),
    }),
};
