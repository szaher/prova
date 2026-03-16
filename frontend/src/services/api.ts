import type {
  AuthUser,
  User,
  UsersListResponse,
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
  Comment,
  CommentsListResponse,
  CreateCommentRequest,
  NotificationPreference,
  NotificationConfig,
  MVPFeatureItem,
  MVPListResponse,
  CreateMVPItemRequest,
  UpdateMVPItemRequest,
  MarketAnalysis,
  GTMStrategy,
  ROIProjection,
  CompetitiveEntry,
  CompetitiveListResponse,
  RiskEntry,
  RiskListResponse,
  Idea,
  IdeaListParams,
  IdeaListResponse,
  CreateIdeaRequest,
  UpdateIdeaRequest,
  CheckDuplicatesRequest,
  CheckDuplicatesResponse,
  ToggleVoteResponse,
  AdvanceStageRequest,
  RegressStageRequest,
  FastTrackRequest,
  IdeaCategory,
  CreateIdeaCategoryRequest,
  UpdateIdeaCategoryRequest,
  IdeaComment,
  IdeaCommentsListResponse,
  CreateIdeaCommentRequest,
  PipelineSummaryResponse,
  ActivityListParams,
  ActivityListResponse,
  LifecycleParams,
  LifecycleResponse,
  PipelineParams,
  PipelineResponse,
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

// Comments endpoints
export const commentsApi = {
  list: (experimentId: string, page = 1, perPage = 20) =>
    request<CommentsListResponse>(
      `/api/v1/experiments/${experimentId}/comments?page=${page}&per_page=${perPage}`
    ),

  create: (experimentId: string, data: CreateCommentRequest) =>
    request<Comment>(`/api/v1/experiments/${experimentId}/comments`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  remove: (experimentId: string, commentId: string) =>
    request<void>(`/api/v1/experiments/${experimentId}/comments/${commentId}`, {
      method: 'DELETE',
    }),
};

// Notification endpoints
export const notificationsApi = {
  getPreferences: () =>
    request<NotificationPreference[]>('/api/v1/notifications/preferences'),

  updatePreferences: (prefs: NotificationPreference[]) =>
    request<void>('/api/v1/notifications/preferences', {
      method: 'PUT',
      body: JSON.stringify(prefs),
    }),

  getAdminConfig: () =>
    request<NotificationConfig>('/api/v1/admin/notifications/config'),

  updateAdminConfig: (config: NotificationConfig) =>
    request<void>('/api/v1/admin/notifications/config', {
      method: 'PUT',
      body: JSON.stringify(config),
    }),
};

// MVP endpoints
export const mvpApi = {
  list: (experimentId: string) =>
    request<MVPListResponse>(`/api/v1/experiments/${experimentId}/mvp-items`),

  create: (experimentId: string, data: CreateMVPItemRequest) =>
    request<MVPFeatureItem>(`/api/v1/experiments/${experimentId}/mvp-items`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  update: (experimentId: string, itemId: string, data: UpdateMVPItemRequest) =>
    request<MVPFeatureItem>(`/api/v1/experiments/${experimentId}/mvp-items/${itemId}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  remove: (experimentId: string, itemId: string) =>
    request<void>(`/api/v1/experiments/${experimentId}/mvp-items/${itemId}`, {
      method: 'DELETE',
    }),
};

// Business Analysis endpoints
export const businessApi = {
  getMarketAnalysis: (experimentId: string) =>
    request<MarketAnalysis>(`/api/v1/experiments/${experimentId}/business/market`),

  upsertMarketAnalysis: (experimentId: string, data: Partial<MarketAnalysis>) =>
    request<MarketAnalysis>(`/api/v1/experiments/${experimentId}/business/market`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),

  getGTMStrategy: (experimentId: string) =>
    request<GTMStrategy>(`/api/v1/experiments/${experimentId}/business/gtm`),

  upsertGTMStrategy: (experimentId: string, data: Partial<GTMStrategy>) =>
    request<GTMStrategy>(`/api/v1/experiments/${experimentId}/business/gtm`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),

  getROIProjection: (experimentId: string) =>
    request<ROIProjection>(`/api/v1/experiments/${experimentId}/business/roi`),

  upsertROIProjection: (experimentId: string, data: Partial<ROIProjection>) =>
    request<ROIProjection>(`/api/v1/experiments/${experimentId}/business/roi`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),

  listCompetitiveEntries: (experimentId: string) =>
    request<CompetitiveListResponse>(`/api/v1/experiments/${experimentId}/business/competitive`),

  createCompetitiveEntry: (experimentId: string, data: Partial<CompetitiveEntry>) =>
    request<CompetitiveEntry>(`/api/v1/experiments/${experimentId}/business/competitive`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  updateCompetitiveEntry: (experimentId: string, entryId: string, data: Partial<CompetitiveEntry>) =>
    request<CompetitiveEntry>(`/api/v1/experiments/${experimentId}/business/competitive/${entryId}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  deleteCompetitiveEntry: (experimentId: string, entryId: string) =>
    request<void>(`/api/v1/experiments/${experimentId}/business/competitive/${entryId}`, {
      method: 'DELETE',
    }),

  listRiskEntries: (experimentId: string) =>
    request<RiskListResponse>(`/api/v1/experiments/${experimentId}/business/risks`),

  createRiskEntry: (experimentId: string, data: Partial<RiskEntry>) =>
    request<RiskEntry>(`/api/v1/experiments/${experimentId}/business/risks`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  updateRiskEntry: (experimentId: string, entryId: string, data: Partial<RiskEntry>) =>
    request<RiskEntry>(`/api/v1/experiments/${experimentId}/business/risks/${entryId}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  deleteRiskEntry: (experimentId: string, entryId: string) =>
    request<void>(`/api/v1/experiments/${experimentId}/business/risks/${entryId}`, {
      method: 'DELETE',
    }),
};

// Admin endpoints
export const adminApi = {
  listUsers: () => request<UsersListResponse>('/api/v1/admin/users'),

  updateUserRole: (subjectId: string, role: UserRole) =>
    request<User>(`/api/v1/admin/users/${subjectId}/role`, {
      method: 'PUT',
      body: JSON.stringify({ role }),
    }),

  updateUserActive: (subjectId: string, isActive: boolean) =>
    request<User>(`/api/v1/admin/users/${subjectId}/active`, {
      method: 'PUT',
      body: JSON.stringify({ is_active: isActive }),
    }),

  getScoreWeights: () => request<ScoreWeight[]>('/api/v1/admin/score-weights'),

  updateScoreWeights: (weights: UpdateScoreWeightsRequest) =>
    request<ScoreWeight[]>('/api/v1/admin/score-weights', {
      method: 'PUT',
      body: JSON.stringify(weights),
    }),
};

// Ideas endpoints
export const ideasApi = {
  create: (data: CreateIdeaRequest) =>
    request<Idea>('/api/v1/ideas', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  list: (params?: IdeaListParams) => {
    const searchParams = new URLSearchParams();
    if (params) {
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          searchParams.append(key, String(value));
        }
      });
    }
    const qs = searchParams.toString();
    return request<IdeaListResponse>(`/api/v1/ideas${qs ? `?${qs}` : ''}`);
  },

  get: (id: string) => request<Idea>(`/api/v1/ideas/${id}`),

  update: (id: string, data: UpdateIdeaRequest) =>
    request<Idea>(`/api/v1/ideas/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  archive: (id: string) =>
    request<Idea>(`/api/v1/ideas/${id}/archive`, { method: 'POST' }),

  checkDuplicates: (data: CheckDuplicatesRequest) =>
    request<CheckDuplicatesResponse>('/api/v1/ideas/check-duplicates', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  toggleVote: (id: string) =>
    request<ToggleVoteResponse>(`/api/v1/ideas/${id}/vote`, { method: 'POST' }),

  advanceStage: (id: string, data: AdvanceStageRequest) =>
    request<Idea>(`/api/v1/ideas/${id}/advance`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  regressStage: (id: string, data: RegressStageRequest) =>
    request<Idea>(`/api/v1/ideas/${id}/regress`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  fastTrack: (id: string, data: FastTrackRequest) =>
    request<Idea>(`/api/v1/ideas/${id}/fast-track`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  listComments: (ideaId: string, page = 1, perPage = 20) =>
    request<IdeaCommentsListResponse>(
      `/api/v1/ideas/${ideaId}/comments?page=${page}&per_page=${perPage}`
    ),

  createComment: (ideaId: string, data: CreateIdeaCommentRequest) =>
    request<IdeaComment>(`/api/v1/ideas/${ideaId}/comments`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  deleteComment: (ideaId: string, commentId: string) =>
    request<void>(`/api/v1/ideas/${ideaId}/comments/${commentId}`, {
      method: 'DELETE',
    }),

  listCategories: () =>
    request<{ categories: IdeaCategory[] }>('/api/v1/ideas/categories'),

  createCategory: (data: CreateIdeaCategoryRequest) =>
    request<IdeaCategory>('/api/v1/ideas/categories', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  updateCategory: (id: string, data: UpdateIdeaCategoryRequest) =>
    request<IdeaCategory>(`/api/v1/ideas/categories/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    }),

  getPipelineSummary: () =>
    request<PipelineSummaryResponse>('/api/v1/ideas/pipeline-summary'),
};

// Timeline endpoints
export const timelineApi = {
  listActivity: (params?: ActivityListParams) => {
    const searchParams = new URLSearchParams();
    if (params) {
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          searchParams.append(key, String(value));
        }
      });
    }
    const qs = searchParams.toString();
    return request<ActivityListResponse>(
      `/api/v1/timeline/activity${qs ? `?${qs}` : ''}`
    );
  },

  getLifecycle: (params?: LifecycleParams) => {
    const searchParams = new URLSearchParams();
    if (params) {
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          searchParams.append(key, String(value));
        }
      });
    }
    const qs = searchParams.toString();
    return request<LifecycleResponse>(
      `/api/v1/timeline/lifecycle${qs ? `?${qs}` : ''}`
    );
  },

  getPipeline: (params?: PipelineParams) => {
    const searchParams = new URLSearchParams();
    if (params) {
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          searchParams.append(key, String(value));
        }
      });
    }
    const qs = searchParams.toString();
    return request<PipelineResponse>(
      `/api/v1/timeline/pipeline${qs ? `?${qs}` : ''}`
    );
  },
};
