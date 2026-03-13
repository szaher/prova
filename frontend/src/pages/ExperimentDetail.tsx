import { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  experimentsApi,
  metricsApi,
  spendApi,
  artifactsApi,
  adminApi,
  webhookMappingsApi,
} from '../services/api';
import { useAuth } from '../hooks/useAuth';
import { ScoreCard } from '../components/ScoreCard';
import { DecisionPanel } from '../components/DecisionPanel';
import type {
  ExperimentDetail,
  CreateMetricRequest,
  UpdateMetricRequest,
  CreateSpendRequest,
  CreateArtifactRequest,
  CreateWebhookMappingRequest,
  WebhookMapping,
  WebhookSourceType,
  ArtifactType,
  ExperimentStatus,
} from '../types';

export function ExperimentDetailPage() {
  const { experimentId } = useParams<{ experimentId: string }>();
  const navigate = useNavigate();
  const { hasRole } = useAuth();
  const queryClient = useQueryClient();

  const [showMetricForm, setShowMetricForm] = useState(false);
  const [editingMetricId, setEditingMetricId] = useState<string | null>(null);
  const [showSpendForm, setShowSpendForm] = useState(false);
  const [showArtifactForm, setShowArtifactForm] = useState(false);
  const [showOwnerPicker, setShowOwnerPicker] = useState(false);
  const [showWebhookForm, setShowWebhookForm] = useState(false);

  // Fetch experiment detail
  const { data: experiment, isLoading, error } = useQuery({
    queryKey: ['experiment', experimentId],
    queryFn: () => experimentsApi.get(experimentId!),
    enabled: !!experimentId,
  });

  // Fetch users for owner reassignment (admin only)
  const { data: users } = useQuery({
    queryKey: ['users'],
    queryFn: () => adminApi.listUsers(),
    enabled: hasRole('admin'),
  });

  // Owner reassignment mutation
  const reassignOwnerMutation = useMutation({
    mutationFn: (newOwnerId: string) => experimentsApi.update(experimentId!, { owner_id: newOwnerId }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] });
      setShowOwnerPicker(false);
    },
  });

  if (isLoading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: '50vh' }}>
        <div style={{ fontSize: '1.25rem', color: '#666' }}>Loading experiment...</div>
      </div>
    );
  }

  if (error || !experiment) {
    return (
      <div style={{ padding: '20px', textAlign: 'center' }}>
        <h2 style={{ color: '#dc2626' }}>Failed to load experiment</h2>
        <button
          onClick={() => navigate('/portfolio')}
          style={{
            marginTop: '20px',
            padding: '10px 20px',
            backgroundColor: '#0066cc',
            color: 'white',
            border: 'none',
            borderRadius: '6px',
            cursor: 'pointer',
          }}
        >
          Back to Experiments
        </button>
      </div>
    );
  }

  return (
    <div style={{ maxWidth: '1200px', margin: '0 auto', padding: '20px' }}>
      {/* Header */}
      <div style={{ marginBottom: '30px' }}>
        <button
          onClick={() => navigate('/portfolio')}
          style={{
            marginBottom: '15px',
            padding: '8px 16px',
            backgroundColor: '#f3f4f6',
            border: '1px solid #ddd',
            borderRadius: '6px',
            cursor: 'pointer',
          }}
        >
          ← Back to Portfolio
        </button>

        <h1 style={{ fontSize: '2rem', marginBottom: '10px' }}>{experiment.title}</h1>

        <div style={{ display: 'flex', gap: '10px', alignItems: 'center', flexWrap: 'wrap', marginBottom: '10px' }}>
          <StatusBadge status={experiment.status} />
          <ReviewStateBadge reviewState={experiment.review_state} />
        </div>

        <div style={{ fontSize: '0.9rem', color: '#666' }}>
          <div>Team: <strong>{experiment.team}</strong></div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '10px', marginTop: '5px' }}>
            <span>Owner: <strong>{experiment.owner_name}</strong></span>
            {hasRole('admin') && (
              <button
                onClick={() => setShowOwnerPicker(!showOwnerPicker)}
                style={{
                  padding: '4px 8px',
                  fontSize: '0.8rem',
                  backgroundColor: '#f3f4f6',
                  border: '1px solid #ddd',
                  borderRadius: '4px',
                  cursor: 'pointer',
                }}
              >
                Reassign
              </button>
            )}
          </div>
          {showOwnerPicker && users && (
            <div style={{ marginTop: '10px', padding: '10px', backgroundColor: '#f9fafb', borderRadius: '6px' }}>
              <label htmlFor="owner-select" style={{ display: 'block', marginBottom: '5px', fontWeight: 'bold' }}>
                Select New Owner:
              </label>
              <select
                id="owner-select"
                onChange={(e) => reassignOwnerMutation.mutate(e.target.value)}
                disabled={reassignOwnerMutation.isPending}
                style={{ padding: '8px', borderRadius: '4px', border: '1px solid #ddd' }}
              >
                <option value="">-- Select Owner --</option>
                {users.map((user) => (
                  <option key={user.subject_id} value={user.subject_id}>
                    {user.display_name} ({user.role})
                  </option>
                ))}
              </select>
            </div>
          )}
        </div>
      </div>

      {/* Problem Statement */}
      <section style={{ marginBottom: '30px', padding: '20px', backgroundColor: '#f9fafb', borderRadius: '8px' }}>
        <h2 style={{ fontSize: '1.5rem', marginBottom: '10px' }}>Problem Statement</h2>
        <p style={{ margin: 0, lineHeight: '1.6' }}>{experiment.problem_statement}</p>
      </section>

      {/* Hypothesis */}
      {experiment.hypothesis && (
        <section style={{ marginBottom: '30px', border: '1px solid #ddd', borderRadius: '8px', padding: '20px' }}>
          <h2 style={{ fontSize: '1.5rem', marginBottom: '15px' }}>Hypothesis</h2>
          <div style={{ marginBottom: '15px' }}>
            <h3 style={{ fontSize: '1.1rem', marginBottom: '5px', color: '#0066cc' }}>Statement</h3>
            <p style={{ margin: 0 }}>{experiment.hypothesis.statement}</p>
          </div>
          <div style={{ marginBottom: '15px' }}>
            <h3 style={{ fontSize: '1.1rem', marginBottom: '5px', color: '#059669' }}>Success Criteria</h3>
            <p style={{ margin: 0 }}>{experiment.hypothesis.success_criteria}</p>
          </div>
          <div>
            <h3 style={{ fontSize: '1.1rem', marginBottom: '5px', color: '#dc2626' }}>Failure Criteria</h3>
            <p style={{ margin: 0 }}>{experiment.hypothesis.failure_criteria}</p>
          </div>
        </section>
      )}

      {/* Metrics */}
      <MetricsSection
        experimentId={experimentId!}
        metrics={experiment.metrics ?? []}
        showForm={showMetricForm}
        setShowForm={setShowMetricForm}
        editingMetricId={editingMetricId}
        setEditingMetricId={setEditingMetricId}
      />

      {/* Spend History */}
      <SpendSection
        experimentId={experimentId!}
        spendRecords={experiment.spend_records ?? []}
        showForm={showSpendForm}
        setShowForm={setShowSpendForm}
      />

      {/* Artifacts */}
      <ArtifactsSection
        experimentId={experimentId!}
        artifacts={experiment.artifacts ?? []}
        showForm={showArtifactForm}
        setShowForm={setShowArtifactForm}
      />

      {/* Score Card */}
      <ScoreCard experimentId={experimentId!} score={experiment.score ?? null} />

      {/* Decision Panel */}
      <DecisionPanel
        experimentId={experimentId!}
        decisions={experiment.decisions ?? []}
        hasSuccessCriteriaMet={false}
      />

      {/* Webhook Mappings (Editor+) */}
      {hasRole('editor') && (
        <WebhookMappingsSection
          experimentId={experimentId!}
          showForm={showWebhookForm}
          setShowForm={setShowWebhookForm}
        />
      )}

      {/* History/Audit Log */}
      <HistorySection history={experiment.history ?? []} />
    </div>
  );
}

// Status Badge Component
function StatusBadge({ status }: { status: ExperimentStatus }) {
  const colors: Record<ExperimentStatus, { bg: string; text: string }> = {
    proposed: { bg: '#e0e7ff', text: '#3730a3' },
    active: { bg: '#d1fae5', text: '#065f46' },
    paused: { bg: '#fef3c7', text: '#92400e' },
    under_review: { bg: '#dbeafe', text: '#1e40af' },
    closed: { bg: '#f3f4f6', text: '#374151' },
  };

  const color = colors[status] || colors.proposed;

  return (
    <span
      style={{
        padding: '4px 12px',
        borderRadius: '12px',
        fontSize: '0.85rem',
        fontWeight: 'bold',
        backgroundColor: color.bg,
        color: color.text,
      }}
    >
      {status.replace('_', ' ').toUpperCase()}
    </span>
  );
}

// Review State Badge Component
function ReviewStateBadge({ reviewState }: { reviewState: string }) {
  const colors: Record<string, { bg: string; text: string }> = {
    draft: { bg: '#f3f4f6', text: '#6b7280' },
    ready_for_review: { bg: '#fef3c7', text: '#92400e' },
    reviewed: { bg: '#d1fae5', text: '#065f46' },
  };

  const color = colors[reviewState] || colors.draft;

  return (
    <span
      style={{
        padding: '4px 12px',
        borderRadius: '12px',
        fontSize: '0.85rem',
        fontWeight: 'bold',
        backgroundColor: color.bg,
        color: color.text,
      }}
    >
      {reviewState.replace('_', ' ').toUpperCase()}
    </span>
  );
}

// Metrics Section Component
function MetricsSection({
  experimentId,
  metrics,
  showForm,
  setShowForm,
  editingMetricId,
  setEditingMetricId,
}: {
  experimentId: string;
  metrics: ExperimentDetail['metrics'];
  showForm: boolean;
  setShowForm: (show: boolean) => void;
  editingMetricId: string | null;
  setEditingMetricId: (id: string | null) => void;
}) {
  const { hasRole } = useAuth();
  const queryClient = useQueryClient();

  const [formData, setFormData] = useState<CreateMetricRequest>({
    name: '',
    unit: '',
    baseline_value: undefined,
    target_value: undefined,
    current_value: undefined,
    measurement_description: '',
  });

  const createMutation = useMutation({
    mutationFn: (data: CreateMetricRequest) => metricsApi.create(experimentId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] });
      setShowForm(false);
      setFormData({ name: '', unit: '', baseline_value: undefined, target_value: undefined, current_value: undefined, measurement_description: '' });
    },
  });

  const updateMutation = useMutation({
    mutationFn: ({ metricId, data }: { metricId: string; data: UpdateMetricRequest }) =>
      metricsApi.update(experimentId, metricId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] });
      setEditingMetricId(null);
      setFormData({ name: '', unit: '', baseline_value: undefined, target_value: undefined, current_value: undefined, measurement_description: '' });
    },
  });

  const handleEdit = (metricId: string) => {
    const metric = metrics.find(m => m.id === metricId);
    if (metric) {
      setFormData({
        name: metric.name,
        unit: metric.unit,
        baseline_value: metric.baseline_value,
        target_value: metric.target_value,
        current_value: metric.current_value,
        measurement_description: metric.measurement_description || '',
      });
      setEditingMetricId(metricId);
      setShowForm(false);
    }
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (editingMetricId) {
      updateMutation.mutate({ metricId: editingMetricId, data: formData });
    } else {
      createMutation.mutate(formData);
    }
  };

  return (
    <section style={{ marginBottom: '30px', border: '1px solid #ddd', borderRadius: '8px', padding: '20px' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
        <h2 style={{ fontSize: '1.5rem', margin: 0 }}>Metrics</h2>
        {hasRole('editor') && !showForm && !editingMetricId && (
          <button
            onClick={() => setShowForm(true)}
            style={{
              padding: '8px 16px',
              backgroundColor: '#0066cc',
              color: 'white',
              border: 'none',
              borderRadius: '6px',
              cursor: 'pointer',
            }}
          >
            + Add Metric
          </button>
        )}
      </div>

      {(showForm || editingMetricId) && (
        <form onSubmit={handleSubmit} style={{ marginBottom: '20px', padding: '15px', backgroundColor: '#f9fafb', borderRadius: '6px' }}>
          <h3 style={{ fontSize: '1.1rem', marginTop: 0 }}>{editingMetricId ? 'Edit Metric' : 'New Metric'}</h3>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '10px', marginBottom: '10px' }}>
            <div>
              <label htmlFor="metric-name" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Name *</label>
              <input
                id="metric-name"
                type="text"
                value={formData.name}
                onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                required
                style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
              />
            </div>
            <div>
              <label htmlFor="metric-unit" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Unit *</label>
              <input
                id="metric-unit"
                type="text"
                value={formData.unit}
                onChange={(e) => setFormData({ ...formData, unit: e.target.value })}
                required
                style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
              />
            </div>
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: '10px', marginBottom: '10px' }}>
            <div>
              <label htmlFor="metric-baseline" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Baseline</label>
              <input
                id="metric-baseline"
                type="number"
                step="any"
                value={formData.baseline_value ?? ''}
                onChange={(e) => setFormData({ ...formData, baseline_value: e.target.value ? parseFloat(e.target.value) : undefined })}
                style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
              />
            </div>
            <div>
              <label htmlFor="metric-current" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Current</label>
              <input
                id="metric-current"
                type="number"
                step="any"
                value={formData.current_value ?? ''}
                onChange={(e) => setFormData({ ...formData, current_value: e.target.value ? parseFloat(e.target.value) : undefined })}
                style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
              />
            </div>
            <div>
              <label htmlFor="metric-target" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Target</label>
              <input
                id="metric-target"
                type="number"
                step="any"
                value={formData.target_value ?? ''}
                onChange={(e) => setFormData({ ...formData, target_value: e.target.value ? parseFloat(e.target.value) : undefined })}
                style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
              />
            </div>
          </div>
          <div style={{ marginBottom: '10px' }}>
            <label htmlFor="metric-description" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Description</label>
            <textarea
              id="metric-description"
              value={formData.measurement_description}
              onChange={(e) => setFormData({ ...formData, measurement_description: e.target.value })}
              rows={2}
              style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
            />
          </div>
          <div style={{ display: 'flex', gap: '10px' }}>
            <button
              type="submit"
              disabled={createMutation.isPending || updateMutation.isPending}
              style={{
                padding: '8px 16px',
                backgroundColor: '#0066cc',
                color: 'white',
                border: 'none',
                borderRadius: '6px',
                cursor: 'pointer',
              }}
            >
              {editingMetricId ? 'Update' : 'Create'}
            </button>
            <button
              type="button"
              onClick={() => {
                setShowForm(false);
                setEditingMetricId(null);
                setFormData({ name: '', unit: '', baseline_value: undefined, target_value: undefined, current_value: undefined, measurement_description: '' });
              }}
              style={{
                padding: '8px 16px',
                backgroundColor: '#f3f4f6',
                color: '#374151',
                border: '1px solid #ddd',
                borderRadius: '6px',
                cursor: 'pointer',
              }}
            >
              Cancel
            </button>
          </div>
        </form>
      )}

      {metrics.length > 0 ? (
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead>
            <tr style={{ backgroundColor: '#f3f4f6', borderBottom: '2px solid #ddd' }}>
              <th style={{ padding: '10px', textAlign: 'left' }}>Name</th>
              <th style={{ padding: '10px', textAlign: 'left' }}>Unit</th>
              <th style={{ padding: '10px', textAlign: 'right' }}>Baseline</th>
              <th style={{ padding: '10px', textAlign: 'right' }}>Current</th>
              <th style={{ padding: '10px', textAlign: 'right' }}>Target</th>
              {hasRole('editor') && <th style={{ padding: '10px', textAlign: 'center' }}>Actions</th>}
            </tr>
          </thead>
          <tbody>
            {metrics.map((metric) => (
              <tr key={metric.id} style={{ borderBottom: '1px solid #e5e7eb' }}>
                <td style={{ padding: '10px' }}>{metric.name}</td>
                <td style={{ padding: '10px' }}>{metric.unit}</td>
                <td style={{ padding: '10px', textAlign: 'right' }}>{metric.baseline_value?.toFixed(2) ?? '-'}</td>
                <td style={{ padding: '10px', textAlign: 'right' }}>{metric.current_value?.toFixed(2) ?? '-'}</td>
                <td style={{ padding: '10px', textAlign: 'right' }}>{metric.target_value?.toFixed(2) ?? '-'}</td>
                {hasRole('editor') && (
                  <td style={{ padding: '10px', textAlign: 'center' }}>
                    <button
                      onClick={() => handleEdit(metric.id)}
                      style={{
                        padding: '4px 8px',
                        fontSize: '0.85rem',
                        backgroundColor: '#f3f4f6',
                        border: '1px solid #ddd',
                        borderRadius: '4px',
                        cursor: 'pointer',
                      }}
                    >
                      Edit
                    </button>
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <p style={{ color: '#666', fontStyle: 'italic' }}>No metrics recorded yet.</p>
      )}
    </section>
  );
}

// Spend Section Component
function SpendSection({
  experimentId,
  spendRecords,
  showForm,
  setShowForm,
}: {
  experimentId: string;
  spendRecords: ExperimentDetail['spend_records'];
  showForm: boolean;
  setShowForm: (show: boolean) => void;
}) {
  const { hasRole } = useAuth();
  const queryClient = useQueryClient();

  const [formData, setFormData] = useState<CreateSpendRequest>({
    amount: 0,
    currency: 'USD',
    description: '',
    recorded_date: new Date().toISOString().split('T')[0],
  });

  const createMutation = useMutation({
    mutationFn: (data: CreateSpendRequest) => spendApi.create(experimentId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] });
      setShowForm(false);
      setFormData({ amount: 0, currency: 'USD', description: '', recorded_date: new Date().toISOString().split('T')[0] });
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    createMutation.mutate(formData);
  };

  const totalSpend = spendRecords.reduce((sum, record) => sum + record.amount, 0);

  return (
    <section style={{ marginBottom: '30px', border: '1px solid #ddd', borderRadius: '8px', padding: '20px' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
        <h2 style={{ fontSize: '1.5rem', margin: 0 }}>Spend History</h2>
        {hasRole('editor') && !showForm && (
          <button
            onClick={() => setShowForm(true)}
            style={{
              padding: '8px 16px',
              backgroundColor: '#0066cc',
              color: 'white',
              border: 'none',
              borderRadius: '6px',
              cursor: 'pointer',
            }}
          >
            + Add Spend
          </button>
        )}
      </div>

      {showForm && (
        <form onSubmit={handleSubmit} style={{ marginBottom: '20px', padding: '15px', backgroundColor: '#f9fafb', borderRadius: '6px' }}>
          <h3 style={{ fontSize: '1.1rem', marginTop: 0 }}>Record Spend</h3>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: '10px', marginBottom: '10px' }}>
            <div>
              <label htmlFor="spend-amount" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Amount *</label>
              <input
                id="spend-amount"
                type="number"
                step="0.01"
                value={formData.amount}
                onChange={(e) => setFormData({ ...formData, amount: parseFloat(e.target.value) })}
                required
                style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
              />
            </div>
            <div>
              <label htmlFor="spend-currency" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Currency *</label>
              <input
                id="spend-currency"
                type="text"
                value={formData.currency}
                onChange={(e) => setFormData({ ...formData, currency: e.target.value })}
                required
                style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
              />
            </div>
            <div>
              <label htmlFor="spend-date" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Date *</label>
              <input
                id="spend-date"
                type="date"
                value={formData.recorded_date}
                onChange={(e) => setFormData({ ...formData, recorded_date: e.target.value })}
                required
                style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
              />
            </div>
          </div>
          <div style={{ marginBottom: '10px' }}>
            <label htmlFor="spend-description" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Description</label>
            <input
              id="spend-description"
              type="text"
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
            />
          </div>
          <div style={{ display: 'flex', gap: '10px' }}>
            <button
              type="submit"
              disabled={createMutation.isPending}
              style={{
                padding: '8px 16px',
                backgroundColor: '#0066cc',
                color: 'white',
                border: 'none',
                borderRadius: '6px',
                cursor: 'pointer',
              }}
            >
              Record
            </button>
            <button
              type="button"
              onClick={() => setShowForm(false)}
              style={{
                padding: '8px 16px',
                backgroundColor: '#f3f4f6',
                color: '#374151',
                border: '1px solid #ddd',
                borderRadius: '6px',
                cursor: 'pointer',
              }}
            >
              Cancel
            </button>
          </div>
        </form>
      )}

      {spendRecords.length > 0 && (
        <div style={{ marginBottom: '15px', padding: '10px', backgroundColor: '#f0f9ff', borderRadius: '6px' }}>
          <strong>Total Spend:</strong> {spendRecords[0]?.currency || 'USD'} {totalSpend.toFixed(2)}
        </div>
      )}

      {spendRecords.length > 0 ? (
        <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
          {spendRecords.map((record) => (
            <li
              key={record.id}
              style={{
                padding: '10px',
                borderBottom: '1px solid #e5e7eb',
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
              }}
            >
              <div>
                <div>
                  <strong>{record.currency} {record.amount.toFixed(2)}</strong>
                </div>
                {record.description && <div style={{ fontSize: '0.9rem', color: '#666' }}>{record.description}</div>}
                <div style={{ fontSize: '0.85rem', color: '#999' }}>
                  Recorded by {record.recorded_by} on {new Date(record.recorded_date).toLocaleDateString()}
                </div>
              </div>
            </li>
          ))}
        </ul>
      ) : (
        <p style={{ color: '#666', fontStyle: 'italic' }}>No spend recorded yet.</p>
      )}
    </section>
  );
}

// Artifacts Section Component
function ArtifactsSection({
  experimentId,
  artifacts,
  showForm,
  setShowForm,
}: {
  experimentId: string;
  artifacts: ExperimentDetail['artifacts'];
  showForm: boolean;
  setShowForm: (show: boolean) => void;
}) {
  const { hasRole } = useAuth();
  const queryClient = useQueryClient();

  const [formData, setFormData] = useState<CreateArtifactRequest>({
    title: '',
    artifact_type: 'document',
    url: '',
  });

  const createMutation = useMutation({
    mutationFn: (data: CreateArtifactRequest) => artifactsApi.create(experimentId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] });
      setShowForm(false);
      setFormData({ title: '', artifact_type: 'document', url: '' });
    },
  });

  const removeMutation = useMutation({
    mutationFn: (artifactId: string) => artifactsApi.remove(experimentId, artifactId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] });
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    createMutation.mutate(formData);
  };

  const artifactTypeColors: Record<ArtifactType, string> = {
    document: '#0066cc',
    demo: '#059669',
    repository: '#7c3aed',
    dashboard: '#dc2626',
    report: '#f59e0b',
  };

  return (
    <section style={{ marginBottom: '30px', border: '1px solid #ddd', borderRadius: '8px', padding: '20px' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
        <h2 style={{ fontSize: '1.5rem', margin: 0 }}>Artifacts</h2>
        {hasRole('editor') && !showForm && (
          <button
            onClick={() => setShowForm(true)}
            style={{
              padding: '8px 16px',
              backgroundColor: '#0066cc',
              color: 'white',
              border: 'none',
              borderRadius: '6px',
              cursor: 'pointer',
            }}
          >
            + Add Artifact
          </button>
        )}
      </div>

      {showForm && (
        <form onSubmit={handleSubmit} style={{ marginBottom: '20px', padding: '15px', backgroundColor: '#f9fafb', borderRadius: '6px' }}>
          <h3 style={{ fontSize: '1.1rem', marginTop: 0 }}>Add Artifact</h3>
          <div style={{ marginBottom: '10px' }}>
            <label htmlFor="artifact-title" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Title *</label>
            <input
              id="artifact-title"
              type="text"
              value={formData.title}
              onChange={(e) => setFormData({ ...formData, title: e.target.value })}
              required
              style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
            />
          </div>
          <div style={{ marginBottom: '10px' }}>
            <label htmlFor="artifact-type" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>Type *</label>
            <select
              id="artifact-type"
              value={formData.artifact_type}
              onChange={(e) => setFormData({ ...formData, artifact_type: e.target.value as ArtifactType })}
              required
              style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
            >
              <option value="document">Document</option>
              <option value="demo">Demo</option>
              <option value="repository">Repository</option>
              <option value="dashboard">Dashboard</option>
              <option value="report">Report</option>
            </select>
          </div>
          <div style={{ marginBottom: '10px' }}>
            <label htmlFor="artifact-url" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>URL *</label>
            <input
              id="artifact-url"
              type="url"
              value={formData.url}
              onChange={(e) => setFormData({ ...formData, url: e.target.value })}
              required
              style={{ width: '100%', padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
            />
          </div>
          <div style={{ display: 'flex', gap: '10px' }}>
            <button
              type="submit"
              disabled={createMutation.isPending}
              style={{
                padding: '8px 16px',
                backgroundColor: '#0066cc',
                color: 'white',
                border: 'none',
                borderRadius: '6px',
                cursor: 'pointer',
              }}
            >
              Add
            </button>
            <button
              type="button"
              onClick={() => setShowForm(false)}
              style={{
                padding: '8px 16px',
                backgroundColor: '#f3f4f6',
                color: '#374151',
                border: '1px solid #ddd',
                borderRadius: '6px',
                cursor: 'pointer',
              }}
            >
              Cancel
            </button>
          </div>
        </form>
      )}

      {artifacts.length > 0 ? (
        <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
          {artifacts.map((artifact) => (
            <li
              key={artifact.id}
              style={{
                padding: '10px',
                borderBottom: '1px solid #e5e7eb',
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
              }}
            >
              <div>
                <div>
                  <a
                    href={artifact.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    style={{ color: '#0066cc', textDecoration: 'none', fontWeight: 'bold' }}
                  >
                    {artifact.title}
                  </a>
                  <span
                    style={{
                      marginLeft: '10px',
                      padding: '2px 8px',
                      borderRadius: '4px',
                      fontSize: '0.75rem',
                      backgroundColor: `${artifactTypeColors[artifact.artifact_type]}20`,
                      color: artifactTypeColors[artifact.artifact_type],
                      fontWeight: 'bold',
                    }}
                  >
                    {artifact.artifact_type}
                  </span>
                </div>
                <div style={{ fontSize: '0.85rem', color: '#666' }}>
                  Added by {artifact.added_by} on {new Date(artifact.created_at).toLocaleDateString()}
                </div>
              </div>
              {hasRole('editor') && (
                <button
                  onClick={() => removeMutation.mutate(artifact.id)}
                  disabled={removeMutation.isPending}
                  style={{
                    padding: '4px 8px',
                    fontSize: '0.85rem',
                    backgroundColor: '#fee',
                    color: '#dc2626',
                    border: '1px solid #fcc',
                    borderRadius: '4px',
                    cursor: 'pointer',
                  }}
                >
                  Remove
                </button>
              )}
            </li>
          ))}
        </ul>
      ) : (
        <p style={{ color: '#666', fontStyle: 'italic' }}>No artifacts added yet.</p>
      )}
    </section>
  );
}

// History Section Component
function HistorySection({ history }: { history: ExperimentDetail['history'] }) {
  const entryTypeLabels: Record<string, string> = {
    status_change: 'Status Changed',
    owner_change: 'Owner Changed',
    decision: 'Decision Recorded',
    metric_update: 'Metric Updated',
    spend_added: 'Spend Added',
    artifact_added: 'Artifact Added',
    webhook_update: 'Webhook Update',
    reopen: 'Experiment Reopened',
  };

  const entryTypeColors: Record<string, string> = {
    status_change: '#0066cc',
    owner_change: '#7c3aed',
    decision: '#059669',
    metric_update: '#f59e0b',
    spend_added: '#dc2626',
    artifact_added: '#06b6d4',
    webhook_update: '#8b5cf6',
    reopen: '#ef4444',
  };

  return (
    <section style={{ marginBottom: '30px', border: '1px solid #ddd', borderRadius: '8px', padding: '20px' }}>
      <h2 style={{ fontSize: '1.5rem', marginBottom: '15px' }}>History & Audit Log</h2>

      {history.length > 0 ? (
        <div style={{ position: 'relative', paddingLeft: '30px' }}>
          <div
            style={{
              position: 'absolute',
              left: '10px',
              top: '10px',
              bottom: '10px',
              width: '2px',
              backgroundColor: '#e5e7eb',
            }}
          />
          {history.map((entry) => (
            <div key={entry.id} style={{ position: 'relative', marginBottom: '20px' }}>
              <div
                style={{
                  position: 'absolute',
                  left: '-26px',
                  width: '12px',
                  height: '12px',
                  borderRadius: '50%',
                  backgroundColor: entryTypeColors[entry.entry_type] || '#6b7280',
                  border: '2px solid white',
                }}
              />
              <div style={{ padding: '10px', backgroundColor: '#f9fafb', borderRadius: '6px', border: '1px solid #e5e7eb' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '5px' }}>
                  <span style={{ fontWeight: 'bold', color: entryTypeColors[entry.entry_type] || '#6b7280' }}>
                    {entryTypeLabels[entry.entry_type] || entry.entry_type}
                  </span>
                  <span style={{ fontSize: '0.85rem', color: '#666' }}>
                    {new Date(entry.created_at).toLocaleString()}
                  </span>
                </div>
                <div style={{ fontSize: '0.9rem', color: '#333' }}>
                  {entry.previous_value && (
                    <div>
                      <span style={{ color: '#dc2626', textDecoration: 'line-through' }}>{entry.previous_value}</span>
                      {' → '}
                    </div>
                  )}
                  <span style={{ color: '#059669', fontWeight: 'bold' }}>{entry.new_value}</span>
                </div>
                {entry.rationale && (
                  <div style={{ marginTop: '5px', fontSize: '0.85rem', color: '#666', fontStyle: 'italic' }}>
                    Rationale: {entry.rationale}
                  </div>
                )}
                <div style={{ marginTop: '5px', fontSize: '0.85rem', color: '#666' }}>
                  By: <strong>{entry.changed_by}</strong>
                </div>
              </div>
            </div>
          ))}
        </div>
      ) : (
        <p style={{ color: '#666', fontStyle: 'italic' }}>No history entries yet.</p>
      )}
    </section>
  );
}

// Webhook Mappings Section Component
function WebhookMappingsSection({
  experimentId,
  showForm,
  setShowForm,
}: {
  experimentId: string;
  showForm: boolean;
  setShowForm: (v: boolean) => void;
}) {
  const queryClient = useQueryClient();

  const { data: rawMappings } = useQuery({
    queryKey: ['webhookMappings', experimentId],
    queryFn: () => webhookMappingsApi.list(experimentId),
  });
  const mappings = rawMappings ?? [];

  const [sourceType, setSourceType] = useState<WebhookSourceType>('github');
  const [sourceIdentifier, setSourceIdentifier] = useState('');
  const [secretRef, setSecretRef] = useState('');
  const [fieldMappings, setFieldMappings] = useState<{ key: string; value: string }[]>([
    { key: '', value: '' },
  ]);

  const createMutation = useMutation({
    mutationFn: (data: CreateWebhookMappingRequest) => webhookMappingsApi.create(experimentId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['webhookMappings', experimentId] });
      setShowForm(false);
      setSourceIdentifier('');
      setSecretRef('');
      setFieldMappings([{ key: '', value: '' }]);
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (mappingId: string) => webhookMappingsApi.remove(experimentId, mappingId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['webhookMappings', experimentId] });
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const mappingObj: Record<string, string> = {};
    fieldMappings.forEach(({ key, value }) => {
      if (key.trim() && value.trim()) {
        mappingObj[key.trim()] = value.trim();
      }
    });
    createMutation.mutate({
      source_type: sourceType,
      source_identifier: sourceIdentifier,
      field_mappings: mappingObj,
      secret_ref: secretRef,
    });
  };

  const addFieldMapping = () => setFieldMappings([...fieldMappings, { key: '', value: '' }]);
  const removeFieldMapping = (index: number) =>
    setFieldMappings(fieldMappings.filter((_, i) => i !== index));
  const updateFieldMapping = (index: number, field: 'key' | 'value', val: string) => {
    const updated = [...fieldMappings];
    updated[index][field] = val;
    setFieldMappings(updated);
  };

  return (
    <section style={{ marginBottom: '30px', border: '1px solid #ddd', borderRadius: '8px', padding: '20px' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
        <h2 style={{ fontSize: '1.5rem', margin: 0 }}>Webhook Mappings</h2>
        <button
          onClick={() => setShowForm(!showForm)}
          style={{
            padding: '8px 16px',
            backgroundColor: '#8b5cf6',
            color: 'white',
            border: 'none',
            borderRadius: '4px',
            cursor: 'pointer',
          }}
        >
          {showForm ? 'Cancel' : 'Add Mapping'}
        </button>
      </div>

      {showForm && (
        <form onSubmit={handleSubmit} style={{ marginBottom: '20px', padding: '15px', backgroundColor: '#f9fafb', borderRadius: '8px' }}>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '10px', marginBottom: '10px' }}>
            <div>
              <label htmlFor="source-type" style={{ display: 'block', fontWeight: 'bold', marginBottom: '4px' }}>Source Type</label>
              <select
                id="source-type"
                value={sourceType}
                onChange={(e) => setSourceType(e.target.value as WebhookSourceType)}
                style={{ width: '100%', padding: '8px', borderRadius: '4px', border: '1px solid #ddd' }}
              >
                <option value="github">GitHub</option>
                <option value="jira">Jira</option>
              </select>
            </div>
            <div>
              <label htmlFor="source-id" style={{ display: 'block', fontWeight: 'bold', marginBottom: '4px' }}>Source Identifier</label>
              <input
                id="source-id"
                type="text"
                value={sourceIdentifier}
                onChange={(e) => setSourceIdentifier(e.target.value)}
                placeholder={sourceType === 'github' ? 'owner/repo' : 'PROJECT-KEY'}
                required
                style={{ width: '100%', padding: '8px', borderRadius: '4px', border: '1px solid #ddd', boxSizing: 'border-box' }}
              />
            </div>
          </div>
          <div style={{ marginBottom: '10px' }}>
            <label htmlFor="secret-ref" style={{ display: 'block', fontWeight: 'bold', marginBottom: '4px' }}>Secret Reference</label>
            <input
              id="secret-ref"
              type="text"
              value={secretRef}
              onChange={(e) => setSecretRef(e.target.value)}
              placeholder="k8s-secret-name or env var key"
              style={{ width: '100%', padding: '8px', borderRadius: '4px', border: '1px solid #ddd', boxSizing: 'border-box' }}
            />
          </div>
          <div style={{ marginBottom: '10px' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '8px' }}>
              <label style={{ fontWeight: 'bold' }}>Field Mappings</label>
              <button type="button" onClick={addFieldMapping} style={{ padding: '4px 10px', fontSize: '0.85rem', cursor: 'pointer' }}>
                + Add Row
              </button>
            </div>
            {fieldMappings.map((fm, idx) => (
              <div key={idx} style={{ display: 'flex', gap: '8px', marginBottom: '6px', alignItems: 'center' }}>
                <input
                  type="text"
                  value={fm.key}
                  onChange={(e) => updateFieldMapping(idx, 'key', e.target.value)}
                  placeholder="Source field (e.g. status)"
                  style={{ flex: 1, padding: '6px', borderRadius: '4px', border: '1px solid #ddd' }}
                />
                <span style={{ fontWeight: 'bold' }}>&rarr;</span>
                <input
                  type="text"
                  value={fm.value}
                  onChange={(e) => updateFieldMapping(idx, 'value', e.target.value)}
                  placeholder="Target field (e.g. experiment_status)"
                  style={{ flex: 1, padding: '6px', borderRadius: '4px', border: '1px solid #ddd' }}
                />
                {fieldMappings.length > 1 && (
                  <button type="button" onClick={() => removeFieldMapping(idx)} style={{ padding: '4px 8px', cursor: 'pointer', color: '#dc2626' }}>
                    X
                  </button>
                )}
              </div>
            ))}
          </div>
          <button
            type="submit"
            disabled={createMutation.isPending || !sourceIdentifier.trim()}
            style={{ padding: '8px 20px', backgroundColor: '#8b5cf6', color: 'white', border: 'none', borderRadius: '4px', cursor: 'pointer' }}
          >
            {createMutation.isPending ? 'Creating...' : 'Create Mapping'}
          </button>
        </form>
      )}

      {mappings.length > 0 ? (
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead>
            <tr style={{ borderBottom: '2px solid #ddd', textAlign: 'left' }}>
              <th style={{ padding: '8px' }}>Source</th>
              <th style={{ padding: '8px' }}>Identifier</th>
              <th style={{ padding: '8px' }}>Mappings</th>
              <th style={{ padding: '8px' }}>Status</th>
              <th style={{ padding: '8px' }}>Actions</th>
            </tr>
          </thead>
          <tbody>
            {mappings.map((m: WebhookMapping) => (
              <tr key={m.id} style={{ borderBottom: '1px solid #eee' }}>
                <td style={{ padding: '8px' }}>
                  <span style={{
                    padding: '2px 8px',
                    borderRadius: '4px',
                    backgroundColor: m.source_type === 'github' ? '#1f2937' : '#0052cc',
                    color: 'white',
                    fontSize: '0.85rem',
                  }}>
                    {m.source_type}
                  </span>
                </td>
                <td style={{ padding: '8px', fontFamily: 'monospace' }}>{m.source_identifier}</td>
                <td style={{ padding: '8px', fontSize: '0.85rem' }}>
                  {Object.entries(m.field_mappings).map(([k, v]) => (
                    <div key={k}><code>{k}</code> &rarr; <code>{v}</code></div>
                  ))}
                </td>
                <td style={{ padding: '8px' }}>
                  <span style={{
                    padding: '2px 8px',
                    borderRadius: '4px',
                    backgroundColor: m.is_active ? '#d1fae5' : '#fef2f2',
                    color: m.is_active ? '#065f46' : '#991b1b',
                    fontSize: '0.85rem',
                  }}>
                    {m.is_active ? 'Active' : 'Inactive'}
                  </span>
                </td>
                <td style={{ padding: '8px' }}>
                  {m.is_active && (
                    <button
                      onClick={() => deleteMutation.mutate(m.id)}
                      disabled={deleteMutation.isPending}
                      style={{ padding: '4px 10px', color: '#dc2626', cursor: 'pointer', border: '1px solid #dc2626', borderRadius: '4px', backgroundColor: 'white' }}
                    >
                      Deactivate
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <p style={{ color: '#666', fontStyle: 'italic' }}>No webhook mappings configured. Add one to enable automatic updates from GitHub or Jira.</p>
      )}
    </section>
  );
}
