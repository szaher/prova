// Enums
export type ExperimentStatus = 'proposed' | 'active' | 'paused' | 'under_review' | 'closed';
export type ReviewState = 'draft' | 'ready_for_review' | 'reviewed';
export type ArtifactType = 'document' | 'demo' | 'repository' | 'dashboard' | 'report';
export type DecisionType = 'stop' | 'continue' | 'standardize' | 'productize';
export type ScoreDimension = 'impact' | 'feasibility' | 'evidence_strength' | 'strategic_alignment' | 'cost_efficiency';
export type WebhookSourceType = 'github' | 'jira';
export type HistoryEntryType = 'status_change' | 'owner_change' | 'decision' | 'metric_update' | 'spend_added' | 'artifact_added' | 'webhook_update' | 'reopen' | 'comment' | 'comment_reply' | 'mvp_item_added' | 'mvp_item_completed';
export type MVPPriority = 'must_have' | 'should_have' | 'nice_to_have';
export type RiskCategory = 'technical' | 'market' | 'regulatory' | 'operational';
export type NotificationChannel = 'email' | 'slack' | 'digest';
export type NotificationEventType = 'status_change' | 'decision' | 'comment' | 'metric_update' | 'ownership_change' | 'stale_warning';
export type UserRole = 'admin' | 'editor' | 'viewer';

// Domain entities
export interface Experiment {
  id: string;
  title: string;
  problem_statement: string;
  team: string;
  owner_id: string;
  owner_name: string;
  status: ExperimentStatus;
  review_state: ReviewState;
  intended_review_date?: string;
  created_at: string;
  updated_at: string;
  closed_at?: string;
}

export interface Hypothesis {
  id: string;
  experiment_id: string;
  statement: string;
  success_criteria: string;
  failure_criteria: string;
  created_at: string;
  updated_at: string;
}

export interface Metric {
  id: string;
  experiment_id: string;
  name: string;
  unit: string;
  baseline_value?: number;
  target_value?: number;
  current_value?: number;
  measurement_description?: string;
  created_at: string;
  updated_at: string;
}

export interface SpendRecord {
  id: string;
  experiment_id: string;
  amount: number;
  currency: string;
  description?: string;
  recorded_date: string;
  recorded_by: string;
  created_at: string;
}

export interface Artifact {
  id: string;
  experiment_id: string;
  title: string;
  artifact_type: ArtifactType;
  url: string;
  added_by: string;
  created_at: string;
}

export interface Decision {
  id: string;
  experiment_id: string;
  decision_type: DecisionType;
  rationale: string;
  reviewer_id: string;
  reviewer_name: string;
  created_at: string;
}

export interface Score {
  id: string;
  experiment_id: string;
  impact: number;
  feasibility: number;
  evidence_strength: number;
  strategic_alignment: number;
  cost_efficiency: number;
  composite_score: number;
  scored_by: string;
  created_at: string;
  updated_at: string;
}

export interface ScoreWeight {
  id: string;
  dimension: ScoreDimension;
  weight: number;
  updated_by: string;
  updated_at: string;
}

export interface WebhookMapping {
  id: string;
  experiment_id: string;
  source_type: WebhookSourceType;
  source_identifier: string;
  field_mappings: Record<string, string>;
  secret_ref: string;
  created_by: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface HistoryEntry {
  id: string;
  experiment_id: string;
  entry_type: HistoryEntryType;
  previous_value?: unknown;
  new_value: unknown;
  changed_by: string;
  rationale?: string;
  created_at: string;
}

export interface AuthUser {
  subject_id: string;
  display_name: string;
  role: UserRole;
}

export interface User {
  id: string;
  subject_id: string;
  display_name: string;
  email: string;
  role: UserRole;
  is_active: boolean;
  last_login_at?: string;
  created_at: string;
  updated_at: string;
}

// API request/response types
export interface CreateExperimentRequest {
  title: string;
  problem_statement: string;
  team: string;
  hypothesis: {
    statement: string;
    success_criteria: string;
    failure_criteria: string;
  };
  intended_review_date?: string;
}

export interface UpdateExperimentRequest {
  title?: string;
  problem_statement?: string;
  team?: string;
  owner_id?: string;
  status?: ExperimentStatus;
  review_state?: ReviewState;
  intended_review_date?: string;
  reopen_rationale?: string;
}

export interface ExperimentListParams {
  team?: string;
  owner_id?: string;
  status?: ExperimentStatus;
  review_state?: ReviewState;
  sort?: string;
  order?: 'asc' | 'desc';
  page?: number;
  per_page?: number;
}

export interface EvidenceCompleteness {
  has_hypothesis: boolean;
  has_baseline_metric: boolean;
  has_target_metric: boolean;
  has_current_metric: boolean;
  has_artifacts: boolean;
  has_decision: boolean;
}

export interface ExperimentListItem extends Experiment {
  composite_score?: number;
  total_spend: number;
  evidence_completeness: EvidenceCompleteness;
  latest_decision?: DecisionType;
  is_stale: boolean;
  is_incomplete: boolean;
}

export interface ExperimentListResponse {
  experiments: ExperimentListItem[];
  total: number;
  page: number;
  per_page: number;
}

export interface ExperimentDetail extends Experiment {
  hypothesis?: Hypothesis;
  metrics: Metric[];
  spend_records: SpendRecord[];
  artifacts: Artifact[];
  decisions: Decision[];
  score?: Score;
  history: HistoryEntry[];
}

export interface DuplicateCheckResponse {
  similar_experiments: Array<{
    id: string;
    title: string;
    similarity_score: number;
  }>;
}

export interface PortfolioKPIs {
  total_experiments: number;
  active_experiments: number;
  experiments_missing_baseline: number;
  experiments_missing_owner: number;
  total_recorded_spend: number;
  spend_currency: string;
  decision_breakdown: Record<string, number>;
  median_cycle_time_days: number | null;
  stale_experiments: number;
  incomplete_experiments: number;
}

export interface PortfolioExperimentItem {
  id: string;
  title: string;
  owner_name: string;
  team: string;
  status: ExperimentStatus;
  composite_score?: number | null;
  total_spend: number;
  latest_decision?: string | null;
  is_stale: boolean;
  is_incomplete: boolean;
  flags: string[];
}

export interface PortfolioSummary {
  generated_at: string;
  kpis: PortfolioKPIs;
  experiments: PortfolioExperimentItem[];
}

// Sub-resource request types
export interface CreateMetricRequest {
  name: string;
  unit: string;
  baseline_value?: number;
  target_value?: number;
  current_value?: number;
  measurement_description?: string;
}

export interface UpdateMetricRequest {
  name?: string;
  unit?: string;
  baseline_value?: number;
  target_value?: number;
  current_value?: number;
  measurement_description?: string;
}

export interface CreateSpendRequest {
  amount: number;
  currency: string;
  description?: string;
  recorded_date: string;
}

export interface CreateArtifactRequest {
  title: string;
  artifact_type: ArtifactType;
  url: string;
}

export interface CreateDecisionRequest {
  decision_type: DecisionType;
  rationale: string;
}

export interface UpsertScoreRequest {
  impact: number;
  feasibility: number;
  evidence_strength: number;
  strategic_alignment: number;
  cost_efficiency: number;
}

export interface CreateWebhookMappingRequest {
  source_type: WebhookSourceType;
  source_identifier: string;
  field_mappings: Record<string, string>;
  secret_ref: string;
}

export interface UpdateUserRoleRequest {
  role: UserRole;
}

export interface UpdateUserActiveRequest {
  is_active: boolean;
}

export interface UsersListResponse {
  users: User[];
}

export interface UpdateScoreWeightsRequest {
  weights: Array<{
    dimension: ScoreDimension;
    weight: number;
  }>;
}

// Comments
export interface Comment {
  id: string;
  experiment_id: string;
  author_id: string;
  author_name: string;
  parent_id?: string;
  content: string;
  is_deleted: boolean;
  replies?: Comment[];
  created_at: string;
  updated_at: string;
}

export interface CreateCommentRequest {
  content: string;
  parent_id?: string;
}

export interface CommentsListResponse {
  comments: Comment[];
  total: number;
  page: number;
  per_page: number;
}

// Notification Preferences
export interface NotificationPreference {
  id: string;
  user_id: string;
  channel: NotificationChannel;
  event_type: NotificationEventType;
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface NotificationConfig {
  email_enabled: boolean;
  slack_enabled: boolean;
  digest_schedule: string;
}

// MVP Feature Items
export interface MVPFeatureItem {
  id: string;
  experiment_id: string;
  name: string;
  description: string;
  priority: MVPPriority;
  acceptance_criteria: string;
  is_completed: boolean;
  is_in_scope: boolean;
  sort_order: number;
  created_at: string;
  updated_at: string;
}

export interface MVPSummary {
  total: number;
  must_have: number;
  should_have: number;
  nice_to_have: number;
  completed: number;
  out_of_scope: number;
  completion_percentage: number;
}

export interface MVPListResponse {
  items: MVPFeatureItem[];
  summary: MVPSummary;
}

export interface CreateMVPItemRequest {
  name: string;
  description?: string;
  priority: MVPPriority;
  acceptance_criteria?: string;
  is_in_scope: boolean;
  sort_order?: number;
}

export interface UpdateMVPItemRequest {
  name?: string;
  description?: string;
  priority?: MVPPriority;
  acceptance_criteria?: string;
  is_completed?: boolean;
  is_in_scope?: boolean;
  sort_order?: number;
}

// Business Analysis
export interface MarketAnalysis {
  id: string;
  experiment_id: string;
  tam_value?: number;
  tam_source?: string;
  tam_confidence?: string;
  sam_value?: number;
  sam_source?: string;
  sam_confidence?: string;
  som_value?: number;
  som_source?: string;
  som_confidence?: string;
  currency: string;
  assessed_at?: string;
  created_at: string;
  updated_at: string;
}

export interface GTMStrategy {
  id: string;
  experiment_id: string;
  target_audience?: string;
  value_proposition?: string;
  channels?: string[];
  pricing_model?: string;
  key_partnerships?: string[];
  launch_timeline_start?: string;
  launch_timeline_end?: string;
  readiness_level: string;
  created_at: string;
  updated_at: string;
}

export interface ROIProjection {
  id: string;
  experiment_id: string;
  costs: Record<string, number>;
  benefits: Record<string, number>;
  payback_period_months?: number;
  discount_rate?: number;
  npv?: number;
  currency: string;
  projection_date?: string;
  created_at: string;
  updated_at: string;
}

export interface CompetitiveEntry {
  id: string;
  experiment_id: string;
  competitor_name: string;
  description?: string;
  feature_scores: Record<string, number>;
  created_at: string;
  updated_at: string;
}

export interface RiskEntry {
  id: string;
  experiment_id: string;
  category: RiskCategory;
  description: string;
  likelihood: number;
  impact: number;
  risk_score: number;
  mitigation?: string;
  created_at: string;
  updated_at: string;
}

export interface RiskSummary {
  total: number;
  critical: number;
  high: number;
  medium: number;
  low: number;
}

export interface RiskListResponse {
  entries: RiskEntry[];
  summary: RiskSummary;
}

export interface CompetitiveListResponse {
  entries: CompetitiveEntry[];
}

// Innovation Pipeline & Ideation
export type PipelineStage = 'p1_ideation' | 'p2_hypothesis' | 'p3_mvp' | 'p4_productization';
export type IdeaStatus = 'submitted' | 'in_progress' | 'archived';

export interface Idea {
  id: string;
  title: string;
  problem_description: string;
  proposed_approach?: string;
  expected_impact?: string;
  category_id: string;
  category_name?: string;
  pipeline_stage: PipelineStage;
  pipeline_stage_display?: string;
  status: IdeaStatus;
  submitter_id: string;
  submitter_name?: string;
  vote_count: number;
  has_voted: boolean;
  experiment_id?: string;
  is_leadership_sponsored: boolean;
  comment_count?: number;
  stage_history?: IdeaStageTransition[];
  created_at: string;
  updated_at: string;
  archived_at?: string;
}

export interface IdeaStageTransition {
  id: string;
  idea_id: string;
  from_stage: PipelineStage;
  to_stage: PipelineStage;
  rationale: string;
  actor_id: string;
  actor_name: string;
  is_fast_track: boolean;
  created_at: string;
}

export interface IdeaCategory {
  id: string;
  name: string;
  display_order: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface IdeaComment {
  id: string;
  idea_id: string;
  author_id: string;
  author_name?: string;
  parent_id?: string;
  content: string;
  is_deleted: boolean;
  replies?: IdeaComment[];
  created_at: string;
  updated_at: string;
}

export interface SimilarIdea {
  id: string;
  title: string;
  similarity_score: number;
}

// Idea API request/response types
export interface CreateIdeaRequest {
  title: string;
  problem_description: string;
  proposed_approach?: string;
  expected_impact?: string;
  category_id: string;
}

export interface UpdateIdeaRequest {
  title?: string;
  problem_description?: string;
  proposed_approach?: string;
  expected_impact?: string;
  category_id?: string;
}

export interface IdeaListParams {
  category_id?: string;
  pipeline_stage?: PipelineStage;
  status?: IdeaStatus;
  sort?: string;
  order?: 'asc' | 'desc';
  page?: number;
  per_page?: number;
}

export interface IdeaListResponse {
  ideas: Idea[];
  total: number;
  page: number;
  per_page: number;
}

export interface ToggleVoteResponse {
  voted: boolean;
  vote_count: number;
}

export interface CheckDuplicatesRequest {
  title: string;
  problem_description: string;
}

export interface CheckDuplicatesResponse {
  similar_ideas: SimilarIdea[];
}

export interface AdvanceStageRequest {
  rationale: string;
}

export interface RegressStageRequest {
  target_stage: PipelineStage;
  rationale: string;
}

export interface FastTrackRequest {
  target_stage: PipelineStage;
  rationale: string;
}

export interface CreateIdeaCategoryRequest {
  name: string;
  display_order?: number;
}

export interface UpdateIdeaCategoryRequest {
  name?: string;
  display_order?: number;
}

export interface CreateIdeaCommentRequest {
  content: string;
  parent_id?: string;
}

export interface IdeaCommentsListResponse {
  comments: IdeaComment[];
  total: number;
  page: number;
  per_page: number;
}

export interface PipelineStageSummary {
  stage: PipelineStage;
  display_name: string;
  count: number;
}

export interface PipelineSummaryResponse {
  stages: PipelineStageSummary[];
  total_ideas: number;
  total_votes: number;
}

// Timeline types
export type ActivityEventType =
  | 'experiment_created'
  | 'status_changed'
  | 'decision_recorded'
  | 'spend_added'
  | 'artifact_added'
  | 'owner_changed'
  | 'idea_submitted'
  | 'idea_stage_transition'
  | 'idea_vote_milestone'
  | 'metric_updated';

export type ActivityEntityType = 'experiment' | 'idea';

export interface ActivityEvent {
  id: string;
  event_type: ActivityEventType;
  entity_type: ActivityEntityType;
  entity_id: string;
  entity_title: string;
  actor_id: string;
  actor_name: string;
  summary: string;
  metadata: Record<string, unknown>;
  created_at: string;
}

export interface ActivityListParams {
  event_type?: ActivityEventType;
  entity_type?: ActivityEntityType;
  from?: string;
  to?: string;
  page?: number;
  per_page?: number;
}

export interface ActivityListResponse {
  events: ActivityEvent[];
  total: number;
  page: number;
  per_page: number;
}

export interface LifecycleSegment {
  status: ExperimentStatus;
  started_at: string;
  ended_at?: string;
  duration_days: number;
}

export interface LifecycleExperiment {
  id: string;
  title: string;
  owner_name: string;
  team: string;
  status: ExperimentStatus;
  created_at: string;
  closed_at?: string;
  duration_days: number;
  segments: LifecycleSegment[];
  decision_outcome?: DecisionType;
}

export interface LifecycleParams {
  status?: ExperimentStatus;
  team?: string;
  sort?: string;
  order?: 'asc' | 'desc';
}

export interface LifecycleResponse {
  experiments: LifecycleExperiment[];
  total: number;
}

export interface StageDwell {
  stage: PipelineStage;
  entered_at: string;
  exited_at?: string;
  dwell_days: number;
  is_current: boolean;
}

export interface PipelineIdea {
  id: string;
  title: string;
  submitter_name: string;
  category_name: string;
  current_stage: PipelineStage;
  created_at: string;
  stages: StageDwell[];
  is_stalled: boolean;
  stalled_days?: number;
}

export interface PipelineAggregate {
  avg_dwell_days: Record<string, number>;
  count_per_stage: Record<string, number>;
  throughput_p4_last_90_days: number;
}

export interface PipelineParams {
  category_id?: string;
  include_archived?: boolean;
}

export interface PipelineResponse {
  ideas: PipelineIdea[];
  aggregates: PipelineAggregate;
  total: number;
}
