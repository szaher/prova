import { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Typography, Button, Card, Tag, Space, Skeleton, Result, Tabs, Descriptions,
  Table, Form, Input, InputNumber, Select, Timeline, Alert, List, Row, Col,
} from 'antd';
import {
  ArrowLeftOutlined, PlusOutlined, EditOutlined, DeleteOutlined,
  LinkOutlined, UserSwitchOutlined, ApiOutlined,
} from '@ant-design/icons';
import {
  experimentsApi, metricsApi, spendApi, artifactsApi, adminApi, webhookMappingsApi,
} from '../services/api';
import { useAuth } from '../hooks/useAuth';
import { ScoreCard } from '../components/ScoreCard';
import { DecisionPanel } from '../components/DecisionPanel';
import type {
  ExperimentDetail, CreateMetricRequest, UpdateMetricRequest,
  CreateSpendRequest, CreateArtifactRequest, CreateWebhookMappingRequest,
  WebhookMapping, WebhookSourceType, ArtifactType, ExperimentStatus,
} from '../types';

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;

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

  const { data: experiment, isLoading, error } = useQuery({
    queryKey: ['experiment', experimentId],
    queryFn: () => experimentsApi.get(experimentId!),
    enabled: !!experimentId,
  });

  const { data: users } = useQuery({
    queryKey: ['users'],
    queryFn: () => adminApi.listUsers(),
    enabled: hasRole('admin'),
  });

  const reassignOwnerMutation = useMutation({
    mutationFn: (newOwnerId: string) => experimentsApi.update(experimentId!, { owner_id: newOwnerId }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] });
      setShowOwnerPicker(false);
    },
  });

  if (isLoading) {
    return (
      <div style={{ maxWidth: 1200, margin: '0 auto', padding: 20 }}>
        <Skeleton active paragraph={{ rows: 2 }} />
        <Row gutter={16} style={{ marginTop: 24 }}>
          <Col span={24}><Skeleton active paragraph={{ rows: 4 }} /></Col>
        </Row>
        <Row gutter={16} style={{ marginTop: 24 }}>
          <Col span={24}><Skeleton active paragraph={{ rows: 6 }} /></Col>
        </Row>
      </div>
    );
  }

  if (error || !experiment) {
    return (
      <Result
        status="error"
        title="Failed to load experiment"
        extra={<Button type="primary" onClick={() => navigate('/portfolio')}>Back to Experiments</Button>}
      />
    );
  }

  const statusColorMap: Record<ExperimentStatus, string> = {
    proposed: 'default', active: 'blue', paused: 'warning', under_review: 'orange', closed: 'success',
  };
  const reviewStateColorMap: Record<string, string> = {
    draft: 'default', ready_for_review: 'warning', reviewed: 'success',
  };

  const tabItems = [
    {
      key: 'overview', label: 'Overview',
      children: (
        <Space direction="vertical" size="large" style={{ width: '100%' }}>
          <Card title="Problem Statement" size="small">
            <Paragraph>{experiment.problem_statement}</Paragraph>
          </Card>
          {experiment.hypothesis && (
            <Card title="Hypothesis" size="small">
              <Descriptions column={1} bordered size="small">
                <Descriptions.Item label="Statement">{experiment.hypothesis.statement}</Descriptions.Item>
                <Descriptions.Item label={<Text type="success">Success Criteria</Text>}>{experiment.hypothesis.success_criteria}</Descriptions.Item>
                <Descriptions.Item label={<Text type="danger">Failure Criteria</Text>}>{experiment.hypothesis.failure_criteria}</Descriptions.Item>
              </Descriptions>
            </Card>
          )}
        </Space>
      ),
    },
    {
      key: 'metrics', label: 'Metrics',
      children: <MetricsSection experimentId={experimentId!} metrics={experiment.metrics ?? []} showForm={showMetricForm} setShowForm={setShowMetricForm} editingMetricId={editingMetricId} setEditingMetricId={setEditingMetricId} />,
    },
    {
      key: 'spend', label: 'Spend',
      children: <SpendSection experimentId={experimentId!} spendRecords={experiment.spend_records ?? []} showForm={showSpendForm} setShowForm={setShowSpendForm} />,
    },
    {
      key: 'artifacts', label: 'Artifacts',
      children: <ArtifactsSection experimentId={experimentId!} artifacts={experiment.artifacts ?? []} showForm={showArtifactForm} setShowForm={setShowArtifactForm} />,
    },
    {
      key: 'scoring', label: 'Score & Decision',
      children: (
        <Space direction="vertical" size="large" style={{ width: '100%' }}>
          <ScoreCard experimentId={experimentId!} score={experiment.score ?? null} />
          <DecisionPanel experimentId={experimentId!} decisions={experiment.decisions ?? []} hasSuccessCriteriaMet={false} />
        </Space>
      ),
    },
    ...(hasRole('editor') ? [{
      key: 'webhooks', label: 'Webhooks',
      children: <WebhookMappingsSection experimentId={experimentId!} showForm={showWebhookForm} setShowForm={setShowWebhookForm} />,
    }] : []),
    {
      key: 'history', label: 'History',
      children: <HistorySection history={experiment.history ?? []} />,
    },
  ];

  return (
    <div style={{ maxWidth: 1200, margin: '0 auto', padding: 20 }}>
      <Space direction="vertical" size="middle" style={{ width: '100%', marginBottom: 24 }}>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/portfolio')}>Back to Portfolio</Button>
        <Title level={2} style={{ margin: 0 }}>{experiment.title}</Title>
        <Space wrap>
          <Tag color={statusColorMap[experiment.status]}>{experiment.status.replace('_', ' ').toUpperCase()}</Tag>
          <Tag color={reviewStateColorMap[experiment.review_state]}>{experiment.review_state.replace('_', ' ').toUpperCase()}</Tag>
        </Space>
        <Descriptions size="small" column={{ xs: 1, sm: 2 }}>
          <Descriptions.Item label="Team">{experiment.team}</Descriptions.Item>
          <Descriptions.Item label="Owner">
            <Space>
              <Text strong>{experiment.owner_name}</Text>
              {hasRole('admin') && (
                <Button size="small" icon={<UserSwitchOutlined />} onClick={() => setShowOwnerPicker(!showOwnerPicker)}>Reassign</Button>
              )}
            </Space>
          </Descriptions.Item>
        </Descriptions>
        {showOwnerPicker && users && (
          <Card size="small" title="Select New Owner">
            <Select
              placeholder="-- Select Owner --"
              onChange={(value: string) => reassignOwnerMutation.mutate(value)}
              disabled={reassignOwnerMutation.isPending}
              loading={reassignOwnerMutation.isPending}
              style={{ width: 300 }}
              options={(Array.isArray(users) ? users : (users as any).users ?? []).map((user: any) => ({
                value: user.subject_id, label: `${user.display_name} (${user.role})`,
              }))}
            />
          </Card>
        )}
      </Space>
      <Tabs defaultActiveKey="overview" items={tabItems} />
    </div>
  );
}

function MetricsSection({ experimentId, metrics, showForm, setShowForm, editingMetricId, setEditingMetricId }: {
  experimentId: string; metrics: ExperimentDetail['metrics']; showForm: boolean; setShowForm: (s: boolean) => void;
  editingMetricId: string | null; setEditingMetricId: (id: string | null) => void;
}) {
  const { hasRole } = useAuth();
  const queryClient = useQueryClient();
  const [formData, setFormData] = useState<CreateMetricRequest>({
    name: '', unit: '', baseline_value: undefined, target_value: undefined, current_value: undefined, measurement_description: '',
  });
  const resetForm = () => setFormData({ name: '', unit: '', baseline_value: undefined, target_value: undefined, current_value: undefined, measurement_description: '' });
  const createMutation = useMutation({
    mutationFn: (data: CreateMetricRequest) => metricsApi.create(experimentId, data),
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] }); setShowForm(false); resetForm(); },
  });
  const updateMutation = useMutation({
    mutationFn: ({ metricId, data }: { metricId: string; data: UpdateMetricRequest }) => metricsApi.update(experimentId, metricId, data),
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] }); setEditingMetricId(null); resetForm(); },
  });
  const handleEdit = (metricId: string) => {
    const metric = metrics.find(m => m.id === metricId);
    if (metric) {
      setFormData({ name: metric.name, unit: metric.unit, baseline_value: metric.baseline_value, target_value: metric.target_value, current_value: metric.current_value, measurement_description: metric.measurement_description || '' });
      setEditingMetricId(metricId); setShowForm(false);
    }
  };
  const handleSubmit = () => {
    if (editingMetricId) updateMutation.mutate({ metricId: editingMetricId, data: formData });
    else createMutation.mutate(formData);
  };
  const handleCancel = () => { setShowForm(false); setEditingMetricId(null); resetForm(); };
  const columns = [
    { title: 'Name', dataIndex: 'name', key: 'name' },
    { title: 'Unit', dataIndex: 'unit', key: 'unit' },
    { title: 'Baseline', dataIndex: 'baseline_value', key: 'baseline_value', align: 'right' as const, render: (v?: number) => v?.toFixed(2) ?? '-' },
    { title: 'Current', dataIndex: 'current_value', key: 'current_value', align: 'right' as const, render: (v?: number) => v?.toFixed(2) ?? '-' },
    { title: 'Target', dataIndex: 'target_value', key: 'target_value', align: 'right' as const, render: (v?: number) => v?.toFixed(2) ?? '-' },
    ...(hasRole('editor') ? [{ title: 'Actions', key: 'actions', align: 'center' as const, render: (_: unknown, record: ExperimentDetail['metrics'][0]) => <Button size="small" icon={<EditOutlined />} onClick={() => handleEdit(record.id)}>Edit</Button> }] : []),
  ];
  return (
    <Card title="Metrics" extra={hasRole('editor') && !showForm && !editingMetricId ? <Button type="primary" icon={<PlusOutlined />} onClick={() => setShowForm(true)}>Add Metric</Button> : null}>
      {(showForm || editingMetricId) && (
        <Card size="small" title={editingMetricId ? 'Edit Metric' : 'New Metric'} style={{ marginBottom: 16, backgroundColor: '#fafafa' }}>
          <Form layout="vertical" onFinish={handleSubmit}>
            <Row gutter={16}>
              <Col xs={24} sm={12}><Form.Item label="Name" required><Input value={formData.name} onChange={e => setFormData({ ...formData, name: e.target.value })} /></Form.Item></Col>
              <Col xs={24} sm={12}><Form.Item label="Unit" required><Input value={formData.unit} onChange={e => setFormData({ ...formData, unit: e.target.value })} /></Form.Item></Col>
            </Row>
            <Row gutter={16}>
              <Col xs={24} sm={8}><Form.Item label="Baseline"><InputNumber value={formData.baseline_value} onChange={v => setFormData({ ...formData, baseline_value: v ?? undefined })} style={{ width: '100%' }} /></Form.Item></Col>
              <Col xs={24} sm={8}><Form.Item label="Current"><InputNumber value={formData.current_value} onChange={v => setFormData({ ...formData, current_value: v ?? undefined })} style={{ width: '100%' }} /></Form.Item></Col>
              <Col xs={24} sm={8}><Form.Item label="Target"><InputNumber value={formData.target_value} onChange={v => setFormData({ ...formData, target_value: v ?? undefined })} style={{ width: '100%' }} /></Form.Item></Col>
            </Row>
            <Form.Item label="Description"><TextArea value={formData.measurement_description} onChange={e => setFormData({ ...formData, measurement_description: e.target.value })} rows={2} /></Form.Item>
            <Space><Button type="primary" htmlType="submit" loading={createMutation.isPending || updateMutation.isPending}>{editingMetricId ? 'Update' : 'Create'}</Button><Button onClick={handleCancel}>Cancel</Button></Space>
          </Form>
        </Card>
      )}
      <Table columns={columns} dataSource={metrics} rowKey="id" pagination={false} locale={{ emptyText: 'No metrics recorded yet.' }} size="small" />
    </Card>
  );
}

function SpendSection({ experimentId, spendRecords, showForm, setShowForm }: {
  experimentId: string; spendRecords: ExperimentDetail['spend_records']; showForm: boolean; setShowForm: (s: boolean) => void;
}) {
  const { hasRole } = useAuth();
  const queryClient = useQueryClient();
  const [formData, setFormData] = useState<CreateSpendRequest>({ amount: 0, currency: 'USD', description: '', recorded_date: new Date().toISOString().split('T')[0] });
  const createMutation = useMutation({
    mutationFn: (data: CreateSpendRequest) => spendApi.create(experimentId, data),
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] }); setShowForm(false); setFormData({ amount: 0, currency: 'USD', description: '', recorded_date: new Date().toISOString().split('T')[0] }); },
  });
  const totalSpend = spendRecords.reduce((s, r) => s + r.amount, 0);
  return (
    <Card title="Spend History" extra={hasRole('editor') && !showForm ? <Button type="primary" icon={<PlusOutlined />} onClick={() => setShowForm(true)}>Add Spend</Button> : null}>
      {showForm && (
        <Card size="small" title="Record Spend" style={{ marginBottom: 16, backgroundColor: '#fafafa' }}>
          <Form layout="vertical" onFinish={() => createMutation.mutate(formData)}>
            <Row gutter={16}>
              <Col xs={24} sm={8}><Form.Item label="Amount" required><InputNumber value={formData.amount} onChange={v => setFormData({ ...formData, amount: v ?? 0 })} style={{ width: '100%' }} step={0.01} min={0} /></Form.Item></Col>
              <Col xs={24} sm={8}><Form.Item label="Currency" required><Input value={formData.currency} onChange={e => setFormData({ ...formData, currency: e.target.value })} /></Form.Item></Col>
              <Col xs={24} sm={8}><Form.Item label="Date" required><Input type="date" value={formData.recorded_date} onChange={e => setFormData({ ...formData, recorded_date: e.target.value })} /></Form.Item></Col>
            </Row>
            <Form.Item label="Description"><Input value={formData.description} onChange={e => setFormData({ ...formData, description: e.target.value })} /></Form.Item>
            <Space><Button type="primary" htmlType="submit" loading={createMutation.isPending}>Record</Button><Button onClick={() => setShowForm(false)}>Cancel</Button></Space>
          </Form>
        </Card>
      )}
      {spendRecords.length > 0 && <Alert type="info" showIcon message={`Total Spend: ${spendRecords[0]?.currency || 'USD'} ${totalSpend.toFixed(2)}`} style={{ marginBottom: 16 }} />}
      <List dataSource={spendRecords} locale={{ emptyText: 'No spend recorded yet.' }} renderItem={record => (
        <List.Item>
          <List.Item.Meta
            title={<Text strong>{record.currency} {record.amount.toFixed(2)}</Text>}
            description={<Space direction="vertical" size={0}>{record.description && <Text>{record.description}</Text>}<Text type="secondary" style={{ fontSize: '0.85rem' }}>Recorded by {record.recorded_by} on {new Date(record.recorded_date).toLocaleDateString()}</Text></Space>}
          />
        </List.Item>
      )} />
    </Card>
  );
}

function ArtifactsSection({ experimentId, artifacts, showForm, setShowForm }: {
  experimentId: string; artifacts: ExperimentDetail['artifacts']; showForm: boolean; setShowForm: (s: boolean) => void;
}) {
  const { hasRole } = useAuth();
  const queryClient = useQueryClient();
  const [formData, setFormData] = useState<CreateArtifactRequest>({ title: '', artifact_type: 'document', url: '' });
  const createMutation = useMutation({
    mutationFn: (data: CreateArtifactRequest) => artifactsApi.create(experimentId, data),
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] }); setShowForm(false); setFormData({ title: '', artifact_type: 'document', url: '' }); },
  });
  const removeMutation = useMutation({
    mutationFn: (artifactId: string) => artifactsApi.remove(experimentId, artifactId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['experiment', experimentId] }),
  });
  const artifactTypeColors: Record<ArtifactType, string> = { document: 'blue', demo: 'green', repository: 'purple', dashboard: 'red', report: 'orange' };
  return (
    <Card title="Artifacts" extra={hasRole('editor') && !showForm ? <Button type="primary" icon={<PlusOutlined />} onClick={() => setShowForm(true)}>Add Artifact</Button> : null}>
      {showForm && (
        <Card size="small" title="Add Artifact" style={{ marginBottom: 16, backgroundColor: '#fafafa' }}>
          <Form layout="vertical" onFinish={() => createMutation.mutate(formData)}>
            <Form.Item label="Title" required><Input value={formData.title} onChange={e => setFormData({ ...formData, title: e.target.value })} /></Form.Item>
            <Form.Item label="Type" required>
              <Select value={formData.artifact_type} onChange={v => setFormData({ ...formData, artifact_type: v as ArtifactType })}
                options={[{ value: 'document', label: 'Document' }, { value: 'demo', label: 'Demo' }, { value: 'repository', label: 'Repository' }, { value: 'dashboard', label: 'Dashboard' }, { value: 'report', label: 'Report' }]} />
            </Form.Item>
            <Form.Item label="URL" required><Input type="url" value={formData.url} onChange={e => setFormData({ ...formData, url: e.target.value })} /></Form.Item>
            <Space><Button type="primary" htmlType="submit" loading={createMutation.isPending}>Add</Button><Button onClick={() => setShowForm(false)}>Cancel</Button></Space>
          </Form>
        </Card>
      )}
      <List dataSource={artifacts} locale={{ emptyText: 'No artifacts added yet.' }} renderItem={artifact => (
        <List.Item actions={hasRole('editor') ? [<Button danger size="small" icon={<DeleteOutlined />} onClick={() => removeMutation.mutate(artifact.id)} loading={removeMutation.isPending}>Remove</Button>] : undefined}>
          <List.Item.Meta
            avatar={<LinkOutlined style={{ fontSize: 20, color: '#1677ff' }} />}
            title={<Space><a href={artifact.url} target="_blank" rel="noopener noreferrer">{artifact.title}</a><Tag color={artifactTypeColors[artifact.artifact_type]}>{artifact.artifact_type}</Tag></Space>}
            description={`Added by ${artifact.added_by} on ${new Date(artifact.created_at).toLocaleDateString()}`}
          />
        </List.Item>
      )} />
    </Card>
  );
}

function formatHistoryValue(value: unknown): string {
  if (value == null) return '';
  if (typeof value === 'string') return value;
  if (typeof value === 'number' || typeof value === 'boolean') return String(value);
  if (typeof value === 'object') {
    const obj = value as Record<string, unknown>;
    if ('from' in obj && 'to' in obj) return `${obj.from} → ${obj.to}`;
    return Object.entries(obj)
      .filter(([, v]) => v != null)
      .map(([k, v]) => `${k}: ${v}`)
      .join(', ');
  }
  return JSON.stringify(value);
}

function HistorySection({ history }: { history: ExperimentDetail['history'] }) {
  const labels: Record<string, string> = { status_change: 'Status Changed', owner_change: 'Owner Changed', decision: 'Decision Recorded', metric_update: 'Metric Updated', spend_added: 'Spend Added', artifact_added: 'Artifact Added', webhook_update: 'Webhook Update', reopen: 'Experiment Reopened' };
  const colors: Record<string, string> = { status_change: 'blue', owner_change: 'purple', decision: 'green', metric_update: 'orange', spend_added: 'red', artifact_added: 'cyan', webhook_update: 'geekblue', reopen: 'magenta' };
  return (
    <Card title="History & Audit Log">
      {history.length > 0 ? (
        <Timeline items={history.map(entry => ({
          key: entry.id, color: colors[entry.entry_type] || 'gray',
          children: (
            <Card size="small" style={{ backgroundColor: '#fafafa' }}>
              <Space direction="vertical" size={4} style={{ width: '100%' }}>
                <Row justify="space-between" align="middle">
                  <Tag color={colors[entry.entry_type] || 'default'}>{labels[entry.entry_type] || entry.entry_type}</Tag>
                  <Text type="secondary" style={{ fontSize: '0.85rem' }}>{new Date(entry.created_at).toLocaleString()}</Text>
                </Row>
                <div>
                  {entry.previous_value != null && <Text delete type="danger">{formatHistoryValue(entry.previous_value)}</Text>}
                  {entry.previous_value != null && <Text> &rarr; </Text>}
                  <Text type="success" strong>{formatHistoryValue(entry.new_value)}</Text>
                </div>
                {entry.rationale && <Text type="secondary" italic style={{ fontSize: '0.85rem' }}>Rationale: {entry.rationale}</Text>}
                <Text type="secondary" style={{ fontSize: '0.85rem' }}>By: <strong>{entry.changed_by}</strong></Text>
              </Space>
            </Card>
          ),
        }))} />
      ) : <Text type="secondary" italic>No history entries yet.</Text>}
    </Card>
  );
}

function WebhookMappingsSection({ experimentId, showForm, setShowForm }: {
  experimentId: string; showForm: boolean; setShowForm: (v: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const { data: rawMappings } = useQuery({ queryKey: ['webhookMappings', experimentId], queryFn: () => webhookMappingsApi.list(experimentId) });
  const mappings = rawMappings ?? [];
  const [sourceType, setSourceType] = useState<WebhookSourceType>('github');
  const [sourceIdentifier, setSourceIdentifier] = useState('');
  const [secretRef, setSecretRef] = useState('');
  const [fieldMappings, setFieldMappings] = useState<{ key: string; value: string }[]>([{ key: '', value: '' }]);
  const createMutation = useMutation({
    mutationFn: (data: CreateWebhookMappingRequest) => webhookMappingsApi.create(experimentId, data),
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['webhookMappings', experimentId] }); setShowForm(false); setSourceIdentifier(''); setSecretRef(''); setFieldMappings([{ key: '', value: '' }]); },
  });
  const deleteMutation = useMutation({
    mutationFn: (mappingId: string) => webhookMappingsApi.remove(experimentId, mappingId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['webhookMappings', experimentId] }),
  });
  const handleSubmit = () => {
    const obj: Record<string, string> = {};
    fieldMappings.forEach(({ key, value }) => { if (key.trim() && value.trim()) obj[key.trim()] = value.trim(); });
    createMutation.mutate({ source_type: sourceType, source_identifier: sourceIdentifier, field_mappings: obj, secret_ref: secretRef });
  };
  const addFM = () => setFieldMappings([...fieldMappings, { key: '', value: '' }]);
  const removeFM = (i: number) => setFieldMappings(fieldMappings.filter((_, idx) => idx !== i));
  const updateFM = (i: number, f: 'key' | 'value', v: string) => { const u = [...fieldMappings]; u[i][f] = v; setFieldMappings(u); };
  const cols = [
    { title: 'Source', dataIndex: 'source_type', key: 'source_type', render: (t: string) => <Tag color={t === 'github' ? '#1f2937' : '#0052cc'}>{t}</Tag> },
    { title: 'Identifier', dataIndex: 'source_identifier', key: 'source_identifier', render: (id: string) => <Text code>{id}</Text> },
    { title: 'Mappings', dataIndex: 'field_mappings', key: 'field_mappings', render: (fm: Record<string, string>) => <Space direction="vertical" size={0}>{Object.entries(fm).map(([k, v]) => <Text key={k} style={{ fontSize: '0.85rem' }}><Text code>{k}</Text> &rarr; <Text code>{v}</Text></Text>)}</Space> },
    { title: 'Status', dataIndex: 'is_active', key: 'is_active', render: (a: boolean) => <Tag color={a ? 'success' : 'error'}>{a ? 'Active' : 'Inactive'}</Tag> },
    { title: 'Actions', key: 'actions', render: (_: unknown, r: WebhookMapping) => r.is_active ? <Button danger size="small" onClick={() => deleteMutation.mutate(r.id)} loading={deleteMutation.isPending}>Deactivate</Button> : null },
  ];
  return (
    <Card title="Webhook Mappings" extra={<Button type={showForm ? 'default' : 'primary'} icon={<ApiOutlined />} onClick={() => setShowForm(!showForm)}>{showForm ? 'Cancel' : 'Add Mapping'}</Button>}>
      {showForm && (
        <Card size="small" title="Create Webhook Mapping" style={{ marginBottom: 16, backgroundColor: '#fafafa' }}>
          <Form layout="vertical" onFinish={handleSubmit}>
            <Row gutter={16}>
              <Col xs={24} sm={12}><Form.Item label="Source Type"><Select value={sourceType} onChange={v => setSourceType(v as WebhookSourceType)} options={[{ value: 'github', label: 'GitHub' }, { value: 'jira', label: 'Jira' }]} /></Form.Item></Col>
              <Col xs={24} sm={12}><Form.Item label="Source Identifier" required><Input value={sourceIdentifier} onChange={e => setSourceIdentifier(e.target.value)} placeholder={sourceType === 'github' ? 'owner/repo' : 'PROJECT-KEY'} /></Form.Item></Col>
            </Row>
            <Form.Item label="Secret Reference"><Input value={secretRef} onChange={e => setSecretRef(e.target.value)} placeholder="k8s-secret-name or env var key" /></Form.Item>
            <Form.Item label={<Space><span>Field Mappings</span><Button type="dashed" size="small" onClick={addFM} icon={<PlusOutlined />}>Add Row</Button></Space>}>
              {fieldMappings.map((fm, i) => (
                <Row gutter={8} key={i} style={{ marginBottom: 8 }}>
                  <Col flex="auto"><Input value={fm.key} onChange={e => updateFM(i, 'key', e.target.value)} placeholder="Source field" /></Col>
                  <Col flex="30px" style={{ textAlign: 'center', lineHeight: '32px' }}>&rarr;</Col>
                  <Col flex="auto"><Input value={fm.value} onChange={e => updateFM(i, 'value', e.target.value)} placeholder="Target field" /></Col>
                  {fieldMappings.length > 1 && <Col flex="32px"><Button danger size="small" icon={<DeleteOutlined />} onClick={() => removeFM(i)} /></Col>}
                </Row>
              ))}
            </Form.Item>
            <Button type="primary" htmlType="submit" loading={createMutation.isPending} disabled={!sourceIdentifier.trim()}>Create Mapping</Button>
          </Form>
        </Card>
      )}
      <Table columns={cols} dataSource={mappings} rowKey="id" pagination={false} locale={{ emptyText: 'No webhook mappings configured.' }} size="small" />
    </Card>
  );
}
