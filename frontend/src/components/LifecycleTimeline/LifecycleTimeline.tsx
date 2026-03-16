import { useState, useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { Select, Spin, Empty, Tooltip, Space, Typography } from 'antd';
import dayjs from 'dayjs';
import { timelineApi } from '../../services/api';
import type {
  ExperimentStatus,
  LifecycleParams,
  DecisionType,
} from '../../types';

const { Text } = Typography;

const STATUS_COLORS: Record<ExperimentStatus, string> = {
  proposed: '#bfbfbf',
  active: '#1890ff',
  paused: '#faad14',
  under_review: '#fa8c16',
  closed: '#d9d9d9',
};

const DECISION_COLORS: Record<DecisionType, string> = {
  stop: '#ff4d4f',
  continue: '#52c41a',
  standardize: '#1890ff',
  productize: '#722ed1',
};

const STATUS_OPTIONS = [
  { value: '', label: 'All Statuses' },
  { value: 'proposed', label: 'Proposed' },
  { value: 'active', label: 'Active' },
  { value: 'paused', label: 'Paused' },
  { value: 'under_review', label: 'Under Review' },
  { value: 'closed', label: 'Closed' },
];

const SORT_OPTIONS = [
  { value: 'created_at', label: 'Start Date' },
  { value: 'duration', label: 'Duration' },
  { value: 'status', label: 'Status' },
  { value: 'team', label: 'Team' },
];

const ORDER_OPTIONS = [
  { value: 'asc', label: 'Ascending' },
  { value: 'desc', label: 'Descending' },
];

const ROW_HEIGHT = 36;
const LABEL_WIDTH = 200;
const CHART_PADDING = 24;

export function LifecycleTimeline() {
  const navigate = useNavigate();
  const [status, setStatus] = useState('');
  const [team, setTeam] = useState('');
  const [sort, setSort] = useState('created_at');
  const [order, setOrder] = useState<'asc' | 'desc'>('asc');

  const params: LifecycleParams = {
    sort,
    order,
    ...(status && { status: status as ExperimentStatus }),
    ...(team && { team }),
  };

  const { data, isLoading } = useQuery({
    queryKey: ['timeline-lifecycle', params],
    queryFn: () => timelineApi.getLifecycle(params),
  });

  const teams = useMemo(() => {
    if (!data) return [];
    const unique = [...new Set(data.experiments.map((e) => e.team))].sort();
    return [{ value: '', label: 'All Teams' }, ...unique.map((t) => ({ value: t, label: t }))];
  }, [data]);

  const { minDate, totalDays } = useMemo(() => {
    if (!data || data.experiments.length === 0) {
      return { minDate: dayjs(), maxDate: dayjs(), totalDays: 1 };
    }
    let min = dayjs(data.experiments[0].created_at);
    let max = dayjs();
    for (const exp of data.experiments) {
      const start = dayjs(exp.created_at);
      if (start.isBefore(min)) min = start;
      if (exp.closed_at) {
        const end = dayjs(exp.closed_at);
        if (end.isAfter(max)) max = end;
      }
    }
    const days = max.diff(min, 'day') || 1;
    return { minDate: min, maxDate: max, totalDays: days };
  }, [data]);

  if (isLoading) {
    return <Spin style={{ display: 'block', margin: '48px auto' }} />;
  }

  if (!data || data.experiments.length === 0) {
    return (
      <>
        <Space wrap style={{ marginBottom: 16 }}>
          <Select value={status} onChange={setStatus} options={STATUS_OPTIONS} style={{ width: 140 }} />
          <Select value={team} onChange={setTeam} options={teams} style={{ width: 160 }} />
          <Select value={sort} onChange={setSort} options={SORT_OPTIONS} style={{ width: 130 }} />
          <Select value={order} onChange={setOrder} options={ORDER_OPTIONS} style={{ width: 120 }} />
        </Space>
        <Empty description="No experiments match the selected filters" />
      </>
    );
  }

  const chartWidth = 800;
  const svgHeight = data.experiments.length * ROW_HEIGHT + CHART_PADDING * 2;

  const dayToX = (date: dayjs.Dayjs) => {
    const offset = date.diff(minDate, 'day');
    return (offset / totalDays) * chartWidth;
  };

  return (
    <div>
      <Space wrap style={{ marginBottom: 16 }}>
        <Select value={status} onChange={setStatus} options={STATUS_OPTIONS} style={{ width: 140 }} />
        <Select value={team} onChange={setTeam} options={teams} style={{ width: 160 }} />
        <Select value={sort} onChange={setSort} options={SORT_OPTIONS} style={{ width: 130 }} />
        <Select value={order} onChange={setOrder} options={ORDER_OPTIONS} style={{ width: 120 }} />
      </Space>

      <div style={{ overflowX: 'auto' }}>
        <div style={{ display: 'flex', minWidth: LABEL_WIDTH + chartWidth + CHART_PADDING }}>
          {/* Labels column */}
          <div style={{ width: LABEL_WIDTH, flexShrink: 0, paddingTop: CHART_PADDING }}>
            {data.experiments.map((exp) => (
              <div
                key={exp.id}
                style={{
                  height: ROW_HEIGHT,
                  display: 'flex',
                  alignItems: 'center',
                  cursor: 'pointer',
                  overflow: 'hidden',
                  whiteSpace: 'nowrap',
                  textOverflow: 'ellipsis',
                  paddingRight: 8,
                }}
                onClick={() => navigate(`/experiments/${exp.id}`)}
              >
                <Text
                  ellipsis={{ tooltip: exp.title }}
                  style={{ fontSize: 12, maxWidth: LABEL_WIDTH - 8 }}
                >
                  {exp.title}
                </Text>
              </div>
            ))}
          </div>

          {/* Gantt chart */}
          <svg width={chartWidth + CHART_PADDING} height={svgHeight}>
            {data.experiments.map((exp, i) => {
              const y = CHART_PADDING + i * ROW_HEIGHT;
              return (
                <g key={exp.id}>
                  {exp.segments.map((seg, si) => {
                    const x = dayToX(dayjs(seg.started_at));
                    const endDate = seg.ended_at ? dayjs(seg.ended_at) : dayjs();
                    const w = Math.max(dayToX(endDate) - x, 2);
                    const color = STATUS_COLORS[seg.status] || '#d9d9d9';
                    return (
                      <Tooltip
                        key={si}
                        title={
                          <div>
                            <div><strong>{exp.title}</strong></div>
                            <div>Owner: {exp.owner_name}</div>
                            <div>Team: {exp.team}</div>
                            <div>Status: {seg.status}</div>
                            <div>Duration: {seg.duration_days} days</div>
                            <div>Total: {exp.duration_days} days</div>
                            {exp.decision_outcome && (
                              <div>Decision: {exp.decision_outcome}</div>
                            )}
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
                          style={{ cursor: 'pointer' }}
                          onClick={() => navigate(`/experiments/${exp.id}`)}
                        />
                      </Tooltip>
                    );
                  })}
                  {/* Transition markers between segments */}
                  {exp.segments.slice(1).map((seg, si) => {
                    const x = dayToX(dayjs(seg.started_at));
                    return (
                      <circle
                        key={`marker-${si}`}
                        cx={x}
                        cy={y + ROW_HEIGHT / 2}
                        r={3}
                        fill="#fff"
                        stroke="#333"
                        strokeWidth={1.5}
                      />
                    );
                  })}
                  {/* Decision outcome marker */}
                  {exp.decision_outcome && exp.closed_at && (
                    <Tooltip title={`Decision: ${exp.decision_outcome}`}>
                      <rect
                        x={dayToX(dayjs(exp.closed_at)) + 4}
                        y={y + 8}
                        width={16}
                        height={ROW_HEIGHT - 16}
                        rx={2}
                        fill={DECISION_COLORS[exp.decision_outcome] || '#999'}
                        stroke="#fff"
                        strokeWidth={1}
                      />
                    </Tooltip>
                  )}
                </g>
              );
            })}
          </svg>
        </div>
      </div>
    </div>
  );
}
