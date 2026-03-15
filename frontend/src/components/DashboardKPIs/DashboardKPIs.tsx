import { Card, Statistic, Row, Col } from 'antd';
import {
  ExperimentOutlined,
  ThunderboltOutlined,
  WarningOutlined,
  ClockCircleOutlined,
  QuestionCircleOutlined,
  DollarOutlined,
  FieldTimeOutlined,
  UserDeleteOutlined,
} from '@ant-design/icons';
import type { PortfolioKPIs } from '../../types';

interface DashboardKPIsProps {
  kpis: PortfolioKPIs;
}

export function DashboardKPIs({ kpis }: DashboardKPIsProps) {
  const pendingDecisions = kpis.decision_breakdown?.pending ?? 0;

  const kpiItems = [
    {
      title: 'Total Experiments',
      value: kpis.total_experiments,
      color: '#374151',
      icon: <ExperimentOutlined />,
    },
    {
      title: 'Active',
      value: kpis.active_experiments,
      color: '#1677ff',
      icon: <ThunderboltOutlined />,
    },
    {
      title: 'Incomplete',
      value: kpis.incomplete_experiments,
      color: '#fa8c16',
      icon: <WarningOutlined />,
    },
    {
      title: 'Stale',
      value: kpis.stale_experiments,
      color: '#ff4d4f',
      icon: <ClockCircleOutlined />,
    },
    {
      title: 'Pending Decision',
      value: pendingDecisions,
      color: '#faad14',
      icon: <QuestionCircleOutlined />,
    },
    {
      title: `Total Spend (${kpis.spend_currency})`,
      value: kpis.total_recorded_spend ?? 0,
      prefix: '$',
      color: '#52c41a',
      icon: <DollarOutlined />,
      formatter: (val: number | string) => Number(val).toLocaleString(),
    },
    {
      title: 'Missing Baseline',
      value: kpis.experiments_missing_baseline,
      color: '#eb2f96',
      icon: <WarningOutlined />,
    },
    {
      title: 'Missing Owner',
      value: kpis.experiments_missing_owner,
      color: '#722ed1',
      icon: <UserDeleteOutlined />,
    },
    ...(kpis.median_cycle_time_days != null
      ? [
          {
            title: 'Median Cycle (days)',
            value: kpis.median_cycle_time_days,
            color: '#13c2c2',
            icon: <FieldTimeOutlined />,
          },
        ]
      : []),
  ];

  return (
    <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
      {kpiItems.map((item) => (
        <Col xs={24} sm={12} md={8} lg={4} key={item.title}>
          <Card hoverable size="small">
            <Statistic
              title={item.title}
              value={item.value}
              prefix={item.prefix}
              valueStyle={{ color: item.color, fontWeight: 700 }}
              formatter={item.formatter}
            />
          </Card>
        </Col>
      ))}
    </Row>
  );
}
