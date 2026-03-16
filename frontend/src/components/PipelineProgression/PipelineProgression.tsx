import { useState, useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { Select, Spin, Empty, Tooltip, Statistic, Row, Col, Card, Space, Typography } from 'antd';
import { WarningOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import { timelineApi } from '../../services/api';
import { ideasApi } from '../../services/api';
import type { PipelineParams, PipelineStage } from '../../types';

const { Text } = Typography;

const STAGE_COLORS: Record<PipelineStage, string> = {
  p1_ideation: '#1890ff',
  p2_hypothesis: '#fa8c16',
  p3_mvp: '#52c41a',
  p4_productization: '#722ed1',
};

const STAGE_LABELS: Record<PipelineStage, string> = {
  p1_ideation: 'P1 Ideation',
  p2_hypothesis: 'P2 Hypothesis',
  p3_mvp: 'P3 MVP',
  p4_productization: 'P4 Productization',
};

const ROW_HEIGHT = 36;
const LABEL_WIDTH = 200;
const CHART_WIDTH = 700;
const CHART_PADDING = 24;

export function PipelineProgression() {
  const navigate = useNavigate();
  const [categoryId, setCategoryId] = useState('');

  const params: PipelineParams = {
    ...(categoryId && { category_id: categoryId }),
  };

  const { data, isLoading } = useQuery({
    queryKey: ['timeline-pipeline', params],
    queryFn: () => timelineApi.getPipeline(params),
  });

  const { data: categoriesData } = useQuery({
    queryKey: ['idea-categories'],
    queryFn: () => ideasApi.listCategories(),
  });

  const categoryOptions = useMemo(() => {
    const base = [{ value: '', label: 'All Categories' }];
    if (categoriesData?.categories) {
      return [
        ...base,
        ...categoriesData.categories.map((c) => ({ value: c.id, label: c.name })),
      ];
    }
    return base;
  }, [categoriesData]);

  const maxDwell = useMemo(() => {
    if (!data) return 1;
    let max = 1;
    for (const idea of data.ideas) {
      const total = idea.stages.reduce((sum, s) => sum + s.dwell_days, 0);
      if (total > max) max = total;
    }
    return max;
  }, [data]);

  if (isLoading) {
    return <Spin style={{ display: 'block', margin: '48px auto' }} />;
  }

  return (
    <div>
      <Space wrap style={{ marginBottom: 16 }}>
        <Select
          value={categoryId}
          onChange={setCategoryId}
          options={categoryOptions}
          style={{ width: 200 }}
        />
      </Space>

      {/* Aggregate Statistics */}
      {data && (
        <Row gutter={16} style={{ marginBottom: 24 }}>
          {Object.entries(STAGE_LABELS).map(([stage, label]) => (
            <Col key={stage} span={4}>
              <Card size="small">
                <Statistic
                  title={label}
                  value={data.aggregates.count_per_stage[stage] ?? 0}
                  suffix="ideas"
                />
                <Text type="secondary" style={{ fontSize: 12 }}>
                  Avg dwell: {(data.aggregates.avg_dwell_days[stage] ?? 0).toFixed(1)}d
                </Text>
              </Card>
            </Col>
          ))}
          <Col span={4}>
            <Card size="small">
              <Statistic
                title="P4 Throughput (90d)"
                value={data.aggregates.throughput_p4_last_90_days}
                suffix="ideas"
              />
            </Card>
          </Col>
          <Col span={4}>
            <Card size="small">
              <Statistic title="Total Ideas" value={data.total} />
            </Card>
          </Col>
        </Row>
      )}

      {/* Pipeline visualization */}
      {!data || data.ideas.length === 0 ? (
        <Empty description="No ideas match the selected filters" />
      ) : (
        <div style={{ overflowX: 'auto' }}>
          {/* Stage color legend */}
          <div style={{ marginBottom: 12, display: 'flex', gap: 16 }}>
            {Object.entries(STAGE_LABELS).map(([stage, label]) => (
              <span key={stage} style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                <span
                  style={{
                    width: 12,
                    height: 12,
                    borderRadius: 2,
                    backgroundColor: STAGE_COLORS[stage as PipelineStage],
                    display: 'inline-block',
                  }}
                />
                <Text style={{ fontSize: 12 }}>{label}</Text>
              </span>
            ))}
          </div>

          <div style={{ display: 'flex', minWidth: LABEL_WIDTH + CHART_WIDTH + CHART_PADDING }}>
            {/* Labels */}
            <div style={{ width: LABEL_WIDTH, flexShrink: 0, paddingTop: CHART_PADDING }}>
              {data.ideas.map((idea) => (
                <div
                  key={idea.id}
                  style={{
                    height: ROW_HEIGHT,
                    display: 'flex',
                    alignItems: 'center',
                    cursor: 'pointer',
                    gap: 4,
                  }}
                  onClick={() => navigate(`/ideas/${idea.id}`)}
                >
                  {idea.is_stalled && (
                    <Tooltip title={`In ${idea.current_stage} for ${idea.stalled_days} days (>30 day threshold)`}>
                      <WarningOutlined style={{ color: '#faad14', fontSize: 12 }} />
                    </Tooltip>
                  )}
                  <Text
                    ellipsis={{ tooltip: idea.title }}
                    style={{ fontSize: 12, maxWidth: LABEL_WIDTH - 28 }}
                  >
                    {idea.title}
                  </Text>
                </div>
              ))}
            </div>

            {/* Chart */}
            <svg
              width={CHART_WIDTH + CHART_PADDING}
              height={data.ideas.length * ROW_HEIGHT + CHART_PADDING * 2}
            >
              {data.ideas.map((idea, i) => {
                const y = CHART_PADDING + i * ROW_HEIGHT;
                let xOffset = 0;
                return (
                  <g key={idea.id}>
                    {idea.stages.map((stage, si) => {
                      const w = Math.max((stage.dwell_days / maxDwell) * CHART_WIDTH, 2);
                      const x = xOffset;
                      xOffset += w;
                      const color = STAGE_COLORS[stage.stage] || '#d9d9d9';
                      const isStalledSegment = stage.is_current && idea.is_stalled;
                      return (
                        <Tooltip
                          key={si}
                          title={
                            <div>
                              <div><strong>{idea.title}</strong></div>
                              <div>Stage: {STAGE_LABELS[stage.stage]}</div>
                              <div>Dwell: {stage.dwell_days} days</div>
                              <div>Entered: {dayjs(stage.entered_at).format('YYYY-MM-DD')}</div>
                              {stage.exited_at && <div>Exited: {dayjs(stage.exited_at).format('YYYY-MM-DD')}</div>}
                              {isStalledSegment && <div style={{ color: '#faad14' }}>Stalled ({idea.stalled_days} days)</div>}
                            </div>
                          }
                        >
                          <rect
                            x={x}
                            y={y + 4}
                            width={w}
                            height={ROW_HEIGHT - 8}
                            rx={3}
                            fill={color}
                            stroke={isStalledSegment ? '#faad14' : 'none'}
                            strokeWidth={isStalledSegment ? 2 : 0}
                            strokeDasharray={isStalledSegment ? '4 2' : undefined}
                            style={{ cursor: 'pointer' }}
                            onClick={() => navigate(`/ideas/${idea.id}`)}
                          />
                        </Tooltip>
                      );
                    })}
                  </g>
                );
              })}
            </svg>
          </div>
        </div>
      )}
    </div>
  );
}
