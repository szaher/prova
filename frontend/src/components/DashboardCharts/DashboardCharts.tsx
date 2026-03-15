import { Card, Row, Col, Typography } from 'antd';
import type { PortfolioKPIs } from '../../types';

const { Text } = Typography;

interface DashboardChartsProps {
  kpis: PortfolioKPIs;
  pipelineStages?: { stage: string; display_name: string; count: number }[];
}

// --- Donut Chart (SVG) ---

interface DonutSegment {
  label: string;
  value: number;
  color: string;
}

function DonutChart({ segments, size = 180, thickness = 32 }: {
  segments: DonutSegment[];
  size?: number;
  thickness?: number;
}) {
  const total = segments.reduce((sum, s) => sum + s.value, 0);
  if (total === 0) {
    return (
      <div style={{ textAlign: 'center', padding: 24 }}>
        <Text type="secondary">No data</Text>
      </div>
    );
  }

  const radius = (size - thickness) / 2;
  const cx = size / 2;
  const cy = size / 2;
  const circumference = 2 * Math.PI * radius;

  let accumulated = 0;
  const arcs = segments.filter(s => s.value > 0).map((seg) => {
    const fraction = seg.value / total;
    const dashLength = fraction * circumference;
    const dashOffset = -(accumulated * circumference) + circumference * 0.25;
    accumulated += fraction;
    return { ...seg, dashLength, dashOffset, fraction };
  });

  return (
    <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 12 }}>
      <div style={{ position: 'relative', width: size, height: size }}>
        <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`}>
          {/* Background ring */}
          <circle cx={cx} cy={cy} r={radius} fill="none" stroke="#f0f0f0" strokeWidth={thickness} />
          {/* Segments */}
          {arcs.map((arc) => (
            <circle
              key={arc.label}
              cx={cx}
              cy={cy}
              r={radius}
              fill="none"
              stroke={arc.color}
              strokeWidth={thickness}
              strokeDasharray={`${arc.dashLength} ${circumference - arc.dashLength}`}
              strokeDashoffset={arc.dashOffset}
              style={{ transition: 'stroke-dasharray 0.6s ease, stroke-dashoffset 0.6s ease' }}
            />
          ))}
        </svg>
        {/* Center text */}
        <div style={{
          position: 'absolute', top: 0, left: 0, width: '100%', height: '100%',
          display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center',
        }}>
          <span style={{ fontSize: 28, fontWeight: 700, color: '#262626', lineHeight: 1 }}>{total}</span>
          <span style={{ fontSize: 12, color: '#8c8c8c' }}>Total</span>
        </div>
      </div>
      {/* Legend */}
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: '4px 16px', justifyContent: 'center' }}>
        {arcs.map((arc) => (
          <div key={arc.label} style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
            <span style={{
              width: 10, height: 10, borderRadius: '50%', backgroundColor: arc.color, flexShrink: 0,
            }} />
            <Text style={{ fontSize: 12 }}>{arc.label}</Text>
            <Text strong style={{ fontSize: 12 }}>{arc.value}</Text>
          </div>
        ))}
      </div>
    </div>
  );
}

// --- Horizontal Bar Chart (CSS) ---

interface BarItem {
  label: string;
  value: number;
  color: string;
}

function HorizontalBarChart({ items }: { items: BarItem[] }) {
  const maxValue = Math.max(...items.map(i => i.value), 1);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
      {items.map((item) => (
        <div key={item.label}>
          <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
            <Text style={{ fontSize: 13 }}>{item.label}</Text>
            <Text strong style={{ fontSize: 13 }}>{item.value}</Text>
          </div>
          <div style={{
            height: 20, backgroundColor: '#f5f5f5', borderRadius: 4, overflow: 'hidden',
          }}>
            <div style={{
              height: '100%',
              width: `${(item.value / maxValue) * 100}%`,
              backgroundColor: item.color,
              borderRadius: 4,
              transition: 'width 0.6s ease',
              minWidth: item.value > 0 ? 4 : 0,
            }} />
          </div>
        </div>
      ))}
    </div>
  );
}

// --- Pipeline Funnel (CSS) ---

function PipelineFunnel({ stages }: {
  stages: { stage: string; display_name: string; count: number }[];
}) {
  const maxCount = Math.max(...stages.map(s => s.count), 1);
  const colors = ['#1890ff', '#fa8c16', '#52c41a', '#722ed1'];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      {stages.map((s, i) => {
        const widthPct = Math.max((s.count / maxCount) * 100, 8);
        return (
          <div key={s.stage} style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <Text style={{ fontSize: 12, width: 110, textAlign: 'right', flexShrink: 0 }}>
              {s.display_name}
            </Text>
            <div style={{ flex: 1 }}>
              <div style={{
                height: 28,
                width: `${widthPct}%`,
                backgroundColor: colors[i % colors.length],
                borderRadius: 4,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                transition: 'width 0.6s ease',
                minWidth: 32,
              }}>
                <Text strong style={{ color: '#fff', fontSize: 13 }}>{s.count}</Text>
              </div>
            </div>
          </div>
        );
      })}
    </div>
  );
}

// --- Main Component ---

export function DashboardCharts({ kpis, pipelineStages }: DashboardChartsProps) {
  const statusSegments: DonutSegment[] = [
    { label: 'Active', value: kpis.active_experiments, color: '#1677ff' },
    { label: 'Incomplete', value: kpis.incomplete_experiments, color: '#fa8c16' },
    { label: 'Stale', value: kpis.stale_experiments, color: '#ff4d4f' },
    {
      label: 'Other',
      value: Math.max(0, kpis.total_experiments - kpis.active_experiments - kpis.incomplete_experiments - kpis.stale_experiments),
      color: '#d9d9d9',
    },
  ];

  const decisionItems: BarItem[] = [
    { label: 'Pending', value: kpis.decision_breakdown?.pending ?? 0, color: '#faad14' },
    { label: 'Continue', value: kpis.decision_breakdown?.continue ?? 0, color: '#1677ff' },
    { label: 'Standardize', value: kpis.decision_breakdown?.standardize ?? 0, color: '#52c41a' },
    { label: 'Productize', value: kpis.decision_breakdown?.productize ?? 0, color: '#722ed1' },
    { label: 'Stop', value: kpis.decision_breakdown?.stop ?? 0, color: '#ff4d4f' },
  ];

  return (
    <Row gutter={[16, 16]}>
      <Col xs={24} md={8}>
        <Card title="Experiment Status" size="small" style={{ height: '100%' }}>
          <DonutChart segments={statusSegments} />
        </Card>
      </Col>
      <Col xs={24} md={8}>
        <Card title="Decision Breakdown" size="small" style={{ height: '100%' }}>
          <HorizontalBarChart items={decisionItems} />
        </Card>
      </Col>
      <Col xs={24} md={8}>
        <Card title="Ideas Pipeline" size="small" style={{ height: '100%' }}>
          {pipelineStages && pipelineStages.length > 0 ? (
            <PipelineFunnel stages={pipelineStages} />
          ) : (
            <div style={{ textAlign: 'center', padding: 24 }}>
              <Text type="secondary">No pipeline data</Text>
            </div>
          )}
        </Card>
      </Col>
    </Row>
  );
}
