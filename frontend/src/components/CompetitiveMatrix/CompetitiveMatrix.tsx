import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Card,
  Table,
  Form,
  Input,
  InputNumber,
  Button,
  Popconfirm,
  Modal,
  Spin,
  Alert,
  Space,
  Empty,
  message,
} from 'antd';
import { PlusOutlined, DeleteOutlined } from '@ant-design/icons';
import { businessApi } from '../../services/api';
import type { CompetitiveEntry } from '../../types';

interface CompetitiveMatrixProps {
  experimentId: string;
  canEdit: boolean;
}

function getScoreColor(score: number): string {
  if (score >= 4) return '#22c55e';
  if (score >= 3) return '#eab308';
  if (score >= 2) return '#f97316';
  return '#ef4444';
}

export function CompetitiveMatrix({ experimentId, canEdit }: CompetitiveMatrixProps) {
  const queryClient = useQueryClient();
  const [messageApi, contextHolder] = message.useMessage();
  const [addModalOpen, setAddModalOpen] = useState(false);
  const [addForm] = Form.useForm();
  const [newFeature, setNewFeature] = useState('');

  const { data, isLoading, isError } = useQuery({
    queryKey: ['competitive-entries', experimentId],
    queryFn: () => businessApi.listCompetitiveEntries(experimentId),
  });

  const createMutation = useMutation({
    mutationFn: (payload: Partial<CompetitiveEntry>) =>
      businessApi.createCompetitiveEntry(experimentId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['competitive-entries', experimentId] });
      setAddModalOpen(false);
      addForm.resetFields();
      messageApi.success('Competitor added');
    },
    onError: () => {
      messageApi.error('Failed to add competitor');
    },
  });

  const updateMutation = useMutation({
    mutationFn: ({ entryId, payload }: { entryId: string; payload: Partial<CompetitiveEntry> }) =>
      businessApi.updateCompetitiveEntry(experimentId, entryId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['competitive-entries', experimentId] });
    },
    onError: () => {
      messageApi.error('Failed to update competitor');
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (entryId: string) =>
      businessApi.deleteCompetitiveEntry(experimentId, entryId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['competitive-entries', experimentId] });
      messageApi.success('Competitor removed');
    },
    onError: () => {
      messageApi.error('Failed to remove competitor');
    },
  });

  const handleAddCompetitor = () => {
    addForm.validateFields().then((values) => {
      createMutation.mutate({
        competitor_name: values.competitor_name,
        description: values.description || undefined,
        feature_scores: {},
      });
    });
  };

  const handleUpdateScore = (
    entryId: string,
    currentScores: Record<string, number>,
    feature: string,
    score: number,
  ) => {
    updateMutation.mutate({
      entryId,
      payload: {
        feature_scores: { ...currentScores, [feature]: score },
      },
    });
  };

  const handleAddFeature = () => {
    const trimmed = newFeature.trim();
    if (!trimmed || !entries.length) return;
    if (allFeatures.includes(trimmed)) return;

    entries.forEach((entry) => {
      if (!(trimmed in (entry.feature_scores || {}))) {
        updateMutation.mutate({
          entryId: entry.id,
          payload: {
            feature_scores: { ...entry.feature_scores, [trimmed]: 0 },
          },
        });
      }
    });
    setNewFeature('');
  };

  if (isLoading) {
    return (
      <div style={{ padding: 40, textAlign: 'center' }}>
        <Spin tip="Loading competitive matrix..." />
      </div>
    );
  }

  if (isError) {
    return <Alert type="error" message="Failed to load competitive data." showIcon />;
  }

  const entries = data?.entries ?? [];

  const allFeatures = Array.from(
    new Set(entries.flatMap((e) => Object.keys(e.feature_scores || {})))
  ).sort();

  const columns = [
    {
      title: 'Competitor',
      dataIndex: 'competitor_name',
      key: 'competitor_name',
      fixed: 'left' as const,
      width: 200,
      render: (name: string, record: CompetitiveEntry) => (
        <div>
          <div style={{ fontWeight: 500 }}>{name}</div>
          {record.description && (
            <div style={{ fontSize: 12, color: '#6b7280' }}>{record.description}</div>
          )}
        </div>
      ),
    },
    ...allFeatures.map((feature) => ({
      title: feature,
      key: feature,
      width: 100,
      align: 'center' as const,
      render: (_: unknown, record: CompetitiveEntry) => {
        const score = record.feature_scores?.[feature] ?? 0;
        return canEdit ? (
          <InputNumber
            min={0}
            max={5}
            value={score}
            onChange={(v) =>
              handleUpdateScore(record.id, record.feature_scores || {}, feature, v ?? 0)
            }
            size="small"
            style={{ width: 60, fontWeight: 600, color: getScoreColor(score) }}
          />
        ) : (
          <span style={{ fontWeight: 600, color: getScoreColor(score) }}>
            {score}/5
          </span>
        );
      },
    })),
    ...(canEdit
      ? [
          {
            title: 'Actions',
            key: 'actions',
            width: 80,
            align: 'center' as const,
            render: (_: unknown, record: CompetitiveEntry) => (
              <Popconfirm
                title="Delete this competitor?"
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

  return (
    <>
      {contextHolder}
      {entries.length === 0 ? (
        <Card>
          <Empty description="No competitors added yet.">
            {canEdit && (
              <Button type="primary" icon={<PlusOutlined />} onClick={() => setAddModalOpen(true)}>
                Add First Competitor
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
            scroll={{ x: 'max-content' }}
            style={{ marginBottom: 16 }}
          />

          {canEdit && (
            <Space style={{ marginBottom: 16 }}>
              <Input
                value={newFeature}
                onChange={(e) => setNewFeature(e.target.value)}
                onPressEnter={(e) => {
                  e.preventDefault();
                  handleAddFeature();
                }}
                placeholder="Add feature column..."
                style={{ width: 200 }}
              />
              <Button onClick={handleAddFeature} disabled={!newFeature.trim()}>
                Add Feature
              </Button>
            </Space>
          )}

          {canEdit && (
            <div>
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => setAddModalOpen(true)}
              >
                Add Competitor
              </Button>
            </div>
          )}
        </>
      )}

      {/* Add Competitor Modal */}
      <Modal
        title="Add Competitor"
        open={addModalOpen}
        onOk={handleAddCompetitor}
        onCancel={() => {
          setAddModalOpen(false);
          addForm.resetFields();
        }}
        confirmLoading={createMutation.isPending}
        okText="Add"
      >
        <Form form={addForm} layout="vertical">
          <Form.Item
            label="Competitor Name"
            name="competitor_name"
            rules={[{ required: true, message: 'Please enter competitor name' }]}
          >
            <Input placeholder="Competitor name" />
          </Form.Item>
          <Form.Item label="Description" name="description">
            <Input placeholder="Brief description" />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
