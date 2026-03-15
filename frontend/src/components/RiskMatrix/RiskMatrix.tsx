import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Card,
  Table,
  Form,
  Input,
  InputNumber,
  Select,
  Button,
  Tag,
  Popconfirm,
  Modal,
  Statistic,
  Spin,
  Alert,
  Row,
  Col,
  Empty,
  message,
} from 'antd';
import { PlusOutlined, DeleteOutlined } from '@ant-design/icons';
import { businessApi } from '../../services/api';
import type { RiskEntry, RiskCategory } from '../../types';

interface RiskMatrixProps {
  experimentId: string;
  canEdit: boolean;
}

const RISK_CATEGORIES: RiskCategory[] = ['technical', 'market', 'regulatory', 'operational'];

const CATEGORY_LABELS: Record<RiskCategory, string> = {
  technical: 'Technical',
  market: 'Market',
  regulatory: 'Regulatory',
  operational: 'Operational',
};

const CATEGORY_COLORS: Record<RiskCategory, string> = {
  technical: 'blue',
  market: 'orange',
  regulatory: 'purple',
  operational: 'cyan',
};

function getSeverityLabel(score: number): string {
  if (score >= 20) return 'Critical';
  if (score >= 12) return 'High';
  if (score >= 6) return 'Medium';
  return 'Low';
}

function getSeverityColor(score: number): string {
  if (score >= 20) return 'red';
  if (score >= 12) return 'orange';
  if (score >= 6) return 'gold';
  return 'green';
}

export function RiskMatrix({ experimentId, canEdit }: RiskMatrixProps) {
  const queryClient = useQueryClient();
  const [messageApi, contextHolder] = message.useMessage();
  const [addModalOpen, setAddModalOpen] = useState(false);
  const [addForm] = Form.useForm();

  const { data, isLoading, isError } = useQuery({
    queryKey: ['risk-entries', experimentId],
    queryFn: () => businessApi.listRiskEntries(experimentId),
  });

  const createMutation = useMutation({
    mutationFn: (payload: Partial<RiskEntry>) =>
      businessApi.createRiskEntry(experimentId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['risk-entries', experimentId] });
      setAddModalOpen(false);
      addForm.resetFields();
      messageApi.success('Risk added');
    },
    onError: () => {
      messageApi.error('Failed to add risk');
    },
  });

  const updateMutation = useMutation({
    mutationFn: ({ entryId, payload }: { entryId: string; payload: Partial<RiskEntry> }) =>
      businessApi.updateRiskEntry(experimentId, entryId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['risk-entries', experimentId] });
    },
    onError: () => {
      messageApi.error('Failed to update risk');
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (entryId: string) =>
      businessApi.deleteRiskEntry(experimentId, entryId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['risk-entries', experimentId] });
      messageApi.success('Risk removed');
    },
    onError: () => {
      messageApi.error('Failed to remove risk');
    },
  });

  const handleAddRisk = () => {
    addForm.validateFields().then((values) => {
      createMutation.mutate({
        category: values.category,
        description: values.description,
        likelihood: values.likelihood,
        impact: values.impact,
        mitigation: values.mitigation || undefined,
      });
    });
  };

  if (isLoading) {
    return (
      <div style={{ padding: 40, textAlign: 'center' }}>
        <Spin tip="Loading risk matrix..." />
      </div>
    );
  }

  if (isError) {
    return <Alert type="error" message="Failed to load risk data." showIcon />;
  }

  const entries = data?.entries ?? [];
  const summary = data?.summary ?? { total: 0, critical: 0, high: 0, medium: 0, low: 0 };

  const columns = [
    {
      title: 'Category',
      dataIndex: 'category',
      key: 'category',
      width: 120,
      render: (category: RiskCategory) => (
        <Tag color={CATEGORY_COLORS[category]}>{CATEGORY_LABELS[category]}</Tag>
      ),
    },
    {
      title: 'Description',
      dataIndex: 'description',
      key: 'description',
      ellipsis: true,
    },
    {
      title: 'Likelihood',
      dataIndex: 'likelihood',
      key: 'likelihood',
      width: 110,
      align: 'center' as const,
      render: (value: number, record: RiskEntry) =>
        canEdit ? (
          <InputNumber
            min={1}
            max={5}
            value={value}
            onChange={(v) =>
              updateMutation.mutate({
                entryId: record.id,
                payload: { likelihood: v ?? 1 },
              })
            }
            size="small"
            style={{ width: 60 }}
          />
        ) : (
          <span style={{ fontWeight: 500 }}>{value}</span>
        ),
    },
    {
      title: 'Impact',
      dataIndex: 'impact',
      key: 'impact',
      width: 100,
      align: 'center' as const,
      render: (value: number, record: RiskEntry) =>
        canEdit ? (
          <InputNumber
            min={1}
            max={5}
            value={value}
            onChange={(v) =>
              updateMutation.mutate({
                entryId: record.id,
                payload: { impact: v ?? 1 },
              })
            }
            size="small"
            style={{ width: 60 }}
          />
        ) : (
          <span style={{ fontWeight: 500 }}>{value}</span>
        ),
    },
    {
      title: 'Risk Score',
      dataIndex: 'risk_score',
      key: 'risk_score',
      width: 140,
      align: 'center' as const,
      sorter: (a: RiskEntry, b: RiskEntry) => a.risk_score - b.risk_score,
      defaultSortOrder: 'descend' as const,
      render: (score: number) => (
        <Tag color={getSeverityColor(score)} style={{ fontWeight: 600 }}>
          {score} - {getSeverityLabel(score)}
        </Tag>
      ),
    },
    {
      title: 'Mitigation',
      dataIndex: 'mitigation',
      key: 'mitigation',
      ellipsis: true,
      render: (text: string) => text || '-',
    },
    ...(canEdit
      ? [
          {
            title: 'Actions',
            key: 'actions',
            width: 80,
            align: 'center' as const,
            render: (_: unknown, record: RiskEntry) => (
              <Popconfirm
                title="Delete this risk?"
                onConfirm={() => deleteMutation.mutate(record.id)}
                okText="Delete"
                cancelText="Cancel"
              >
                <Button
                  type="text"
                  danger
                  icon={<DeleteOutlined />}
                  size="small"
                  loading={deleteMutation.isPending}
                />
              </Popconfirm>
            ),
          },
        ]
      : []),
  ];

  // Compute the preview score for the add form
  const AddFormPreview = () => {
    const likelihood = Form.useWatch('likelihood', addForm) ?? 3;
    const impact = Form.useWatch('impact', addForm) ?? 3;
    const previewScore = likelihood * impact;
    return (
      <div style={{ marginTop: 8, fontSize: 14 }}>
        Risk Score Preview:{' '}
        <Tag color={getSeverityColor(previewScore)} style={{ fontWeight: 600 }}>
          {previewScore} - {getSeverityLabel(previewScore)}
        </Tag>
      </div>
    );
  };

  return (
    <>
      {contextHolder}
      {/* Summary Section */}
      <Card size="small" style={{ marginBottom: 16 }}>
        <Row gutter={16}>
          <Col>
            <Statistic title="Total Risks" value={summary.total} />
          </Col>
          <Col>
            <Statistic
              title="Critical"
              value={summary.critical}
              valueStyle={{ color: '#cf1322' }}
            />
          </Col>
          <Col>
            <Statistic
              title="High"
              value={summary.high}
              valueStyle={{ color: '#d46b08' }}
            />
          </Col>
          <Col>
            <Statistic
              title="Medium"
              value={summary.medium}
              valueStyle={{ color: '#d4b106' }}
            />
          </Col>
          <Col>
            <Statistic
              title="Low"
              value={summary.low}
              valueStyle={{ color: '#389e0d' }}
            />
          </Col>
        </Row>
      </Card>

      {/* Risk Table */}
      {entries.length === 0 ? (
        <Card>
          <Empty description="No risks identified yet.">
            {canEdit && (
              <Button type="primary" icon={<PlusOutlined />} onClick={() => setAddModalOpen(true)}>
                Add First Risk
              </Button>
            )}
          </Empty>
        </Card>
      ) : (
        <>
          <Table
            dataSource={entries}
            columns={columns}
            pagination={false}
            size="small"
            rowKey="id"
            style={{ marginBottom: 16 }}
          />

          {canEdit && (
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setAddModalOpen(true)}
            >
              Add Risk
            </Button>
          )}
        </>
      )}

      {/* Add Risk Modal */}
      <Modal
        title="Add Risk"
        open={addModalOpen}
        onOk={handleAddRisk}
        onCancel={() => {
          setAddModalOpen(false);
          addForm.resetFields();
        }}
        confirmLoading={createMutation.isPending}
        okText="Add Risk"
        width={600}
      >
        <Form
          form={addForm}
          layout="vertical"
          initialValues={{ category: 'technical', likelihood: 3, impact: 3 }}
        >
          <Row gutter={16}>
            <Col span={8}>
              <Form.Item
                label="Category"
                name="category"
                rules={[{ required: true }]}
              >
                <Select
                  options={RISK_CATEGORIES.map((cat) => ({
                    value: cat,
                    label: CATEGORY_LABELS[cat],
                  }))}
                />
              </Form.Item>
            </Col>
            <Col span={16}>
              <Form.Item
                label="Description"
                name="description"
                rules={[{ required: true, message: 'Please describe the risk' }]}
              >
                <Input placeholder="Describe the risk..." />
              </Form.Item>
            </Col>
          </Row>
          <Row gutter={16}>
            <Col span={6}>
              <Form.Item
                label="Likelihood (1-5)"
                name="likelihood"
                rules={[{ required: true }]}
              >
                <InputNumber min={1} max={5} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={6}>
              <Form.Item
                label="Impact (1-5)"
                name="impact"
                rules={[{ required: true }]}
              >
                <InputNumber min={1} max={5} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item label="Mitigation" name="mitigation">
                <Input placeholder="How will this risk be mitigated?" />
              </Form.Item>
            </Col>
          </Row>
          <AddFormPreview />
        </Form>
      </Modal>
    </>
  );
}
