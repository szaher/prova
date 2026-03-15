import { useState } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Typography, Button, Card, Tag, Space, Skeleton, Result, Descriptions,
  Timeline, Popconfirm, Row, Col, message,
} from 'antd';
import {
  ArrowLeftOutlined, EditOutlined, DeleteOutlined, LikeOutlined, LikeFilled,
  CrownOutlined, LinkOutlined, ThunderboltOutlined,
} from '@ant-design/icons';
import { ideasApi } from '../services/api';
import { useAuth } from '../hooks/useAuth';
import { PipelineIndicator } from '../components/PipelineIndicator';
import { StageTransition } from '../components/StageTransition';
import { IdeaComments } from '../components/IdeaComments';
import { IdeaForm } from '../components/IdeaForm';
import type { PipelineStage } from '../types';

const { Title, Text, Paragraph } = Typography;

const STAGE_LABELS: Record<PipelineStage, string> = {
  p1_ideation: 'P1: Ideation',
  p2_hypothesis: 'P2: Hypothesis',
  p3_mvp: 'P3: MVP',
  p4_productization: 'P4: Productization',
};

export function IdeaDetailPage() {
  const { ideaId } = useParams<{ ideaId: string }>();
  const navigate = useNavigate();
  const { user, hasRole } = useAuth();
  const queryClient = useQueryClient();

  const [showEditForm, setShowEditForm] = useState(false);
  const [showStageTransition, setShowStageTransition] = useState(false);

  const { data: idea, isLoading, error } = useQuery({
    queryKey: ['idea', ideaId],
    queryFn: () => ideasApi.get(ideaId!),
    enabled: !!ideaId,
  });

  const toggleVoteMutation = useMutation({
    mutationFn: () => ideasApi.toggleVote(ideaId!),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['idea', ideaId] });
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
    },
  });

  const archiveMutation = useMutation({
    mutationFn: () => ideasApi.archive(ideaId!),
    onSuccess: () => {
      message.success('Idea archived successfully');
      navigate('/ideas');
    },
  });

  if (isLoading) {
    return (
      <div style={{ maxWidth: 1200, margin: '0 auto', padding: 20 }}>
        <Skeleton active paragraph={{ rows: 2 }} />
        <Row gutter={16} style={{ marginTop: 24 }}>
          <Col span={24}><Skeleton active paragraph={{ rows: 6 }} /></Col>
        </Row>
      </div>
    );
  }

  if (error || !idea) {
    return (
      <Result
        status="error"
        title="Failed to load idea"
        extra={<Button type="primary" onClick={() => navigate('/ideas')}>Back to Ideas</Button>}
      />
    );
  }

  const canEdit = idea.pipeline_stage === 'p1_ideation' &&
    (user?.subject_id === idea.submitter_id || hasRole('editor') || hasRole('admin'));
  const canManageStages = hasRole('editor') || hasRole('admin');

  return (
    <div style={{ maxWidth: 1200, margin: '0 auto', padding: 20 }}>
      <Space direction="vertical" size="large" style={{ width: '100%' }}>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/ideas')}>
          Back to Ideas
        </Button>

        <Card>
          <Space direction="vertical" size="middle" style={{ width: '100%' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <Title level={2} style={{ margin: 0 }}>{idea.title}</Title>
              {idea.is_leadership_sponsored && (
                <Tag icon={<CrownOutlined />} color="gold" style={{ fontSize: '1rem', padding: '4px 12px' }}>
                  Leadership Sponsored
                </Tag>
              )}
            </div>

            <Space wrap>
              {idea.category_name && (
                <Tag color="default">{idea.category_name}</Tag>
              )}
              <Tag color={idea.status === 'submitted' ? 'blue' : idea.status === 'in_progress' ? 'green' : 'default'}>
                {idea.status.replace('_', ' ').toUpperCase()}
              </Tag>
            </Space>

            <PipelineIndicator currentStage={idea.pipeline_stage} />

            <Descriptions column={{ xs: 1, sm: 2 }} size="small">
              <Descriptions.Item label="Submitted By">
                {idea.submitter_name || 'Unknown'}
              </Descriptions.Item>
              <Descriptions.Item label="Submitted On">
                {new Date(idea.created_at).toLocaleDateString()}
              </Descriptions.Item>
              <Descriptions.Item label="Last Updated">
                {new Date(idea.updated_at).toLocaleString()}
              </Descriptions.Item>
              <Descriptions.Item label="Comments">
                {idea.comment_count || 0}
              </Descriptions.Item>
            </Descriptions>

            <Space wrap>
              <Button
                type={idea.has_voted ? 'primary' : 'default'}
                icon={idea.has_voted ? <LikeFilled /> : <LikeOutlined />}
                onClick={() => toggleVoteMutation.mutate()}
                loading={toggleVoteMutation.isPending}
                size="large"
              >
                {idea.vote_count} Vote{idea.vote_count !== 1 ? 's' : ''}
              </Button>

              {canEdit && (
                <Button
                  icon={<EditOutlined />}
                  onClick={() => setShowEditForm(true)}
                >
                  Edit
                </Button>
              )}

              {canManageStages && (
                <Button
                  type="primary"
                  icon={<ThunderboltOutlined />}
                  onClick={() => setShowStageTransition(true)}
                >
                  Manage Stage
                </Button>
              )}

              {hasRole('admin') && (
                <Popconfirm
                  title="Archive this idea?"
                  description="This action will mark the idea as archived."
                  onConfirm={() => archiveMutation.mutate()}
                  okText="Archive"
                  cancelText="Cancel"
                >
                  <Button
                    danger
                    icon={<DeleteOutlined />}
                    loading={archiveMutation.isPending}
                  >
                    Archive
                  </Button>
                </Popconfirm>
              )}
            </Space>
          </Space>
        </Card>

        <Card title="Problem Description" size="small">
          <Paragraph style={{ whiteSpace: 'pre-wrap' }}>
            {idea.problem_description}
          </Paragraph>
        </Card>

        {idea.proposed_approach && (
          <Card title="Proposed Approach" size="small">
            <Paragraph style={{ whiteSpace: 'pre-wrap' }}>
              {idea.proposed_approach}
            </Paragraph>
          </Card>
        )}

        {idea.expected_impact && (
          <Card title="Expected Impact" size="small">
            <Paragraph style={{ whiteSpace: 'pre-wrap' }}>
              {idea.expected_impact}
            </Paragraph>
          </Card>
        )}

        {idea.experiment_id && (
          <Card title="Linked Experiment" size="small">
            <Space>
              <LinkOutlined style={{ fontSize: 20, color: '#1677ff' }} />
              <Link to={`/experiments/${idea.experiment_id}`}>
                <Button type="link" style={{ padding: 0 }}>
                  View Experiment
                </Button>
              </Link>
            </Space>
          </Card>
        )}

        {idea.stage_history && idea.stage_history.length > 0 && (
          <Card title="Stage History" size="small">
            <Timeline
              items={idea.stage_history.map((transition) => ({
                key: transition.id,
                color: transition.is_fast_track ? 'red' : 'blue',
                children: (
                  <Card size="small" style={{ backgroundColor: '#fafafa' }}>
                    <Space direction="vertical" size={4} style={{ width: '100%' }}>
                      <Row justify="space-between" align="middle">
                        <Space>
                          <Text strong>
                            {STAGE_LABELS[transition.from_stage]} → {STAGE_LABELS[transition.to_stage]}
                          </Text>
                          {transition.is_fast_track && (
                            <Tag color="red" icon={<ThunderboltOutlined />}>Fast-Track</Tag>
                          )}
                        </Space>
                        <Text type="secondary" style={{ fontSize: '0.85rem' }}>
                          {new Date(transition.created_at).toLocaleString()}
                        </Text>
                      </Row>
                      {transition.rationale && (
                        <Text type="secondary" italic style={{ fontSize: '0.9rem' }}>
                          Rationale: {transition.rationale}
                        </Text>
                      )}
                      <Text type="secondary" style={{ fontSize: '0.85rem' }}>
                        By: <strong>{transition.actor_name}</strong>
                      </Text>
                    </Space>
                  </Card>
                ),
              }))}
            />
          </Card>
        )}

        <IdeaComments ideaId={ideaId!} />
      </Space>

      <IdeaForm
        visible={showEditForm}
        onClose={() => setShowEditForm(false)}
        onSuccess={() => setShowEditForm(false)}
        initialValues={idea}
        ideaId={idea.id}
      />

      <StageTransition
        idea={idea}
        visible={showStageTransition}
        onClose={() => setShowStageTransition(false)}
        onSuccess={() => setShowStageTransition(false)}
        userRole={user?.role || 'viewer'}
      />
    </div>
  );
}
