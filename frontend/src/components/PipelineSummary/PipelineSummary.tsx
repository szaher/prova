import React from 'react';
import { Card, Row, Col, Statistic, Spin, Empty } from 'antd';
import { useQuery } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { ideasApi } from '../../services/api';
import type { PipelineStage } from '../../types';

const STAGE_COLORS: Record<PipelineStage, string> = {
  p1_ideation: '#1890ff',
  p2_hypothesis: '#fa8c16',
  p3_mvp: '#52c41a',
  p4_productization: '#722ed1',
};

const STAGE_LABELS: Record<PipelineStage, string> = {
  p1_ideation: 'P1: Ideation',
  p2_hypothesis: 'P2: Hypothesis',
  p3_mvp: 'P3: MVP',
  p4_productization: 'P4: Productization',
};

export const PipelineSummary: React.FC = () => {
  const navigate = useNavigate();

  const { data, isLoading, error } = useQuery({
    queryKey: ['pipelineSummary'],
    queryFn: () => ideasApi.getPipelineSummary(),
  });

  if (isLoading) {
    return (
      <Card title="Pipeline Overview">
        <div style={{ textAlign: 'center', padding: '40px 0' }}>
          <Spin size="large" />
        </div>
      </Card>
    );
  }

  if (error || !data) {
    return (
      <Card title="Pipeline Overview">
        <Empty description="Failed to load pipeline summary" />
      </Card>
    );
  }

  const handleStageClick = (stage: PipelineStage) => {
    navigate(`/ideas?pipeline_stage=${stage}`);
  };

  return (
    <Card title="Pipeline Overview">
      <Row gutter={16}>
        {data.stages.map((stageSummary) => (
          <Col xs={24} sm={12} md={6} key={stageSummary.stage}>
            <Card
              hoverable
              onClick={() => handleStageClick(stageSummary.stage)}
              style={{
                marginBottom: 16,
                borderColor: STAGE_COLORS[stageSummary.stage],
                cursor: 'pointer',
              }}
            >
              <Statistic
                title={STAGE_LABELS[stageSummary.stage]}
                value={stageSummary.count}
                valueStyle={{ color: STAGE_COLORS[stageSummary.stage] }}
              />
            </Card>
          </Col>
        ))}
      </Row>

      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col xs={24} sm={12}>
          <Statistic
            title="Total Ideas"
            value={data.total_ideas}
            valueStyle={{ color: '#3f8600' }}
          />
        </Col>
        <Col xs={24} sm={12}>
          <Statistic
            title="Total Votes"
            value={data.total_votes}
            valueStyle={{ color: '#cf1322' }}
          />
        </Col>
      </Row>
    </Card>
  );
};
